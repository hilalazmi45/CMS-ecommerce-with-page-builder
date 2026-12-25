<?php

declare(strict_types=1);

namespace App\Policies;

use App\Domain\Shipping\Models\ShippingZone;
use App\Models\User;
use App\Services\RBACService;

class ShippingZonePolicy
{
    public function __construct(private RBACService $rbac) {}

    public function viewAny(User $user): bool
    {
        return $this->rbac->hasPermission($user, 'shipping.view');
    }

    public function create(User $user): bool
    {
        return $this->rbac->hasPermission($user, 'shipping.create');
    }

    public function update(User $user, ShippingZone $zone): bool
    {
        return $this->rbac->hasPermission($user, 'shipping.update');
    }

    public function delete(User $user, ShippingZone $zone): bool
    {
        return $this->rbac->hasPermission($user, 'shipping.delete');
    }
}
