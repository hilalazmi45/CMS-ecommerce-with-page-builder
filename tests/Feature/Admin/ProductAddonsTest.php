<?php

declare(strict_types=1);

use App\Domain\Addons\Models\ProductAddonGroup;
use App\Domain\Addons\Models\ProductAddonOption;
use App\Domain\Catalogue\Models\Product;
use App\Models\Permission;
use App\Models\Role;
use App\Models\User;

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

/**
 * Create an admin user with the given permission codes.
 */
function addonAdminWith(string ...$codes): User
{
    $user = User::factory()->create();
    $role = Role::factory()->create(['level' => 2]);

    foreach ($codes as $code) {
        $perm = Permission::factory()->code($code)->create();
        $role->permissions()->attach($perm);
    }

    $user->roles()->attach($role);

    return $user;
}

/**
 * Create a minimal simple product. Add-ons apply to simple and variable
 * products alike (e.g. warranty options), unlike variations.
 */
function makeSimpleProduct(): Product
{
    return Product::create([
        'name' => 'Test Simple '.uniqid(),
        'slug' => 'test-simple-'.uniqid(),
        'type' => 'simple',
        'status' => 'draft',
        'manage_stock' => false,
        'stock_quantity' => null,
        'backorders' => 'no',
    ]);
}

// ---------------------------------------------------------------------------
// Creating — happy path
// ---------------------------------------------------------------------------

test('creating a product with addon groups and options persists both', function () {
    $user = addonAdminWith('catalogue.create');

    $this->actingAs($user)
        ->post(route('admin.products.store'), [
            'name' => 'Phone With Warranty',
            'type' => 'simple',
            'status' => 'draft',
            'addon_groups' => [
                [
                    'name' => 'Warranty',
                    'type' => 'warranty',
                    'selection_mode' => 'single',
                    'is_required' => false,
                    'options' => [
                        ['label' => 'No warranty', 'price_delta' => 0, 'is_default' => true],
                        ['label' => '2-Year Extended', 'price_delta' => 9900, 'sku' => 'WARR-2Y'],
                    ],
                ],
            ],
        ])
        ->assertRedirect();

    $product = Product::where('name', 'Phone With Warranty')->firstOrFail();
    $groups = $product->addonGroups()->with('options')->get();

    expect($groups)->toHaveCount(1);
    expect($groups[0]->name)->toBe('Warranty')
        ->and($groups[0]->type)->toBe('warranty')
        ->and($groups[0]->selection_mode)->toBe('single');

    $options = $groups[0]->options;
    expect($options)->toHaveCount(2);
    expect($options[0]->label)->toBe('No warranty')->and($options[0]->price_delta)->toBe(0);
    expect($options[1]->label)->toBe('2-Year Extended')
        ->and($options[1]->price_delta)->toBe(9900)
        ->and($options[1]->sku)->toBe('WARR-2Y');
});

test('creating a product without addon_groups behaves exactly as before', function () {
    $user = addonAdminWith('catalogue.create');

    $this->actingAs($user)
        ->post(route('admin.products.store'), [
            'name' => 'Plain Product',
            'type' => 'simple',
            'status' => 'draft',
        ])
        ->assertRedirect();

    $product = Product::where('name', 'Plain Product')->firstOrFail();
    expect($product->addonGroups()->count())->toBe(0);
});

// ---------------------------------------------------------------------------
// Updating — sync by ulid, add, remove (soft delete)
// ---------------------------------------------------------------------------

test('updating a product syncs existing addon group/option by ulid and adds new ones', function () {
    $user = addonAdminWith('catalogue.create', 'catalogue.update');
    $product = makeSimpleProduct();

    $group = ProductAddonGroup::create([
        'product_id' => $product->id,
        'name' => 'Warranty',
        'type' => 'warranty',
        'selection_mode' => 'single',
        'is_active' => true,
    ]);
    $option = ProductAddonOption::create([
        'addon_group_id' => $group->id,
        'label' => 'No warranty',
        'price_delta' => 0,
        'is_active' => true,
    ]);

    $this->actingAs($user)
        ->patch(route('admin.products.update', $product->ulid), [
            'name' => $product->name,
            'type' => 'simple',
            'status' => 'draft',
            'addon_groups' => [
                [
                    'ulid' => $group->ulid,
                    'name' => 'Warranty', // unchanged
                    'type' => 'warranty',
                    'selection_mode' => 'single',
                    'options' => [
                        [
                            'ulid' => $option->ulid,
                            'label' => 'No warranty',
                            'price_delta' => 0,
                        ],
                        [
                            'label' => '2-Year Extended', // new option
                            'price_delta' => 9900,
                        ],
                    ],
                ],
            ],
        ])
        ->assertRedirect()
        ->assertSessionHasNoErrors();

    $groups = $product->fresh()->addonGroups()->with('options')->get();
    expect($groups)->toHaveCount(1);
    expect($groups[0]->id)->toBe($group->id); // same row updated, not recreated

    $options = $groups[0]->options;
    expect($options)->toHaveCount(2);
    $existing = $options->firstWhere('ulid', $option->ulid);
    expect($existing)->not()->toBeNull()->and($existing->id)->toBe($option->id);
    $new = $options->firstWhere('ulid', '!=', $option->ulid);
    expect($new)->not()->toBeNull()->and($new->label)->toBe('2-Year Extended');
});

test('updating a product soft-deletes addon groups not in the submitted list', function () {
    $user = addonAdminWith('catalogue.create', 'catalogue.update');
    $product = makeSimpleProduct();

    $keepGroup = ProductAddonGroup::create([
        'product_id' => $product->id,
        'name' => 'Warranty',
        'type' => 'warranty',
        'selection_mode' => 'single',
        'is_active' => true,
    ]);
    $removedGroup = ProductAddonGroup::create([
        'product_id' => $product->id,
        'name' => 'Bundle',
        'type' => 'bundle',
        'selection_mode' => 'multiple',
        'is_active' => true,
    ]);

    $this->actingAs($user)
        ->patch(route('admin.products.update', $product->ulid), [
            'name' => $product->name,
            'type' => 'simple',
            'status' => 'draft',
            'addon_groups' => [
                [
                    'ulid' => $keepGroup->ulid,
                    'name' => 'Warranty',
                    'type' => 'warranty',
                    'selection_mode' => 'single',
                ],
            ],
        ])
        ->assertRedirect()
        ->assertSessionHasNoErrors();

    expect($product->fresh()->addonGroups()->count())->toBe(1);

    // Soft-deleted — the row still exists (deleted_at set), not hard-deleted,
    // so historical order/cart snapshots referencing it can still resolve.
    $this->assertSoftDeleted('product_addon_groups', ['id' => $removedGroup->id]);
    $this->assertDatabaseHas('product_addon_groups', ['id' => $removedGroup->id]);
});

test('updating a product soft-deletes addon options not in the submitted list', function () {
    $user = addonAdminWith('catalogue.create', 'catalogue.update');
    $product = makeSimpleProduct();

    $group = ProductAddonGroup::create([
        'product_id' => $product->id,
        'name' => 'Warranty',
        'type' => 'warranty',
        'selection_mode' => 'single',
        'is_active' => true,
    ]);
    $keepOption = ProductAddonOption::create([
        'addon_group_id' => $group->id,
        'label' => 'No warranty',
        'price_delta' => 0,
        'is_active' => true,
    ]);
    $removedOption = ProductAddonOption::create([
        'addon_group_id' => $group->id,
        'label' => '1-Year Extended',
        'price_delta' => 4900,
        'is_active' => true,
    ]);

    $this->actingAs($user)
        ->patch(route('admin.products.update', $product->ulid), [
            'name' => $product->name,
            'type' => 'simple',
            'status' => 'draft',
            'addon_groups' => [
                [
                    'ulid' => $group->ulid,
                    'name' => 'Warranty',
                    'type' => 'warranty',
                    'selection_mode' => 'single',
                    'options' => [
                        ['ulid' => $keepOption->ulid, 'label' => 'No warranty', 'price_delta' => 0],
                    ],
                ],
            ],
        ])
        ->assertRedirect()
        ->assertSessionHasNoErrors();

    expect($group->fresh()->options()->count())->toBe(1);
    $this->assertSoftDeleted('product_addon_options', ['id' => $removedOption->id]);
});

test('updating a product without the addon_groups key leaves existing groups untouched', function () {
    $user = addonAdminWith('catalogue.create', 'catalogue.update');
    $product = makeSimpleProduct();

    ProductAddonGroup::create([
        'product_id' => $product->id,
        'name' => 'Warranty',
        'type' => 'warranty',
        'selection_mode' => 'single',
        'is_active' => true,
    ]);

    // Submit an update with no `addon_groups` key at all — must not touch add-ons.
    $this->actingAs($user)
        ->patch(route('admin.products.update', $product->ulid), [
            'name' => 'Renamed but same product',
            'type' => 'simple',
            'status' => 'draft',
        ])
        ->assertRedirect()
        ->assertSessionHasNoErrors();

    expect($product->fresh()->addonGroups()->count())->toBe(1);
});

// ---------------------------------------------------------------------------
// Validation
// ---------------------------------------------------------------------------

test('store validates addon_groups.*.type must be an allowed value', function () {
    $user = addonAdminWith('catalogue.create');

    $this->actingAs($user)
        ->post(route('admin.products.store'), [
            'name' => 'Bad Type',
            'type' => 'simple',
            'status' => 'draft',
            'addon_groups' => [
                ['name' => 'X', 'type' => 'not-a-real-type', 'selection_mode' => 'single'],
            ],
        ])
        ->assertSessionHasErrors(['addon_groups.0.type']);
});

test('store validates addon_groups.*.options.*.price_delta is required and an integer', function () {
    $user = addonAdminWith('catalogue.create');

    $this->actingAs($user)
        ->post(route('admin.products.store'), [
            'name' => 'Bad Price Delta',
            'type' => 'simple',
            'status' => 'draft',
            'addon_groups' => [
                [
                    'name' => 'Warranty',
                    'type' => 'warranty',
                    'selection_mode' => 'single',
                    'options' => [
                        ['label' => 'Broken', 'price_delta' => 'not-a-number'],
                    ],
                ],
            ],
        ])
        ->assertSessionHasErrors(['addon_groups.0.options.0.price_delta']);
});

test('store validates addon_groups.*.options.*.label is required', function () {
    $user = addonAdminWith('catalogue.create');

    $this->actingAs($user)
        ->post(route('admin.products.store'), [
            'name' => 'Missing Label',
            'type' => 'simple',
            'status' => 'draft',
            'addon_groups' => [
                [
                    'name' => 'Warranty',
                    'type' => 'warranty',
                    'selection_mode' => 'single',
                    'options' => [
                        ['price_delta' => 100],
                    ],
                ],
            ],
        ])
        ->assertSessionHasErrors(['addon_groups.0.options.0.label']);
});
