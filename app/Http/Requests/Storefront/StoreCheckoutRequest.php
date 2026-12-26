<?php

declare(strict_types=1);

namespace App\Http\Requests\Storefront;

use App\Domain\Payments\Services\PaymentGatewayManager;
use App\Domain\Shipping\Models\ShippingZoneMethod;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

class StoreCheckoutRequest extends FormRequest
{
    private ?bool $isPickupMethod = null;

    public function authorize(): bool
    {
        return true;
    }

    protected function prepareForValidation(): void
    {
        // A pickup order has no shipping address to fall back to, so billing
        // details must always be collected directly (§23 LP-3).
        if ($this->isPickupMethod()) {
            $this->merge(['billing_same_as_shipping' => false]);
        } else {
            $this->merge(['pickup_location_id' => null]);
        }
    }

    /**
     * @return array<string, mixed>
     */
    public function rules(): array
    {
        return [
            // Contact
            'email' => ['required', 'email', 'max:191'],
            'phone' => ['nullable', 'string', 'max:50'],

            // Shipping recipient/address — not required when a local_pickup
            // method is selected, since nothing is shipped (§23 LP-3).
            // shipping_country/state stay required regardless: they drive
            // shipping-zone/method eligibility matching (ShippingService),
            // which pickup methods are matched through exactly like any other.
            'shipping_first_name' => [Rule::requiredIf(fn () => ! $this->isPickupMethod()), 'nullable', 'string', 'max:191'],
            'shipping_last_name' => [Rule::requiredIf(fn () => ! $this->isPickupMethod()), 'nullable', 'string', 'max:191'],
            'shipping_company' => ['nullable', 'string', 'max:191'],
            'shipping_address_1' => [Rule::requiredIf(fn () => ! $this->isPickupMethod()), 'nullable', 'string', 'max:255'],
            'shipping_address_2' => ['nullable', 'string', 'max:255'],
            'shipping_city' => [Rule::requiredIf(fn () => ! $this->isPickupMethod()), 'nullable', 'string', 'max:191'],
            'shipping_state' => ['nullable', 'string', 'max:191'],
            'shipping_postcode' => ['nullable', 'string', 'max:20'],
            'shipping_country' => ['required', 'string', 'size:2'],

            // Billing toggle — forced to false for pickup in prepareForValidation()
            'billing_same_as_shipping' => ['boolean'],

            // Billing address — required when billing differs from shipping
            // (always the case for pickup orders).
            'billing_first_name' => ['required_if:billing_same_as_shipping,false', 'nullable', 'string', 'max:191'],
            'billing_last_name' => ['required_if:billing_same_as_shipping,false', 'nullable', 'string', 'max:191'],
            'billing_company' => ['nullable', 'string', 'max:191'],
            'billing_address_1' => ['required_if:billing_same_as_shipping,false', 'nullable', 'string', 'max:255'],
            'billing_address_2' => ['nullable', 'string', 'max:255'],
            'billing_city' => ['required_if:billing_same_as_shipping,false', 'nullable', 'string', 'max:191'],
            'billing_state' => ['nullable', 'string', 'max:191'],
            'billing_postcode' => ['nullable', 'string', 'max:20'],
            'billing_country' => ['nullable', 'string', 'size:2'],

            // Method / payment
            'shipping_method_id' => ['required', 'integer', 'exists:shipping_zone_methods,id'],
            'pickup_location_id' => [
                Rule::requiredIf(fn () => $this->isPickupMethod()),
                'nullable',
                'integer',
                Rule::exists('pickup_locations', 'id')->where(
                    fn ($query) => $query->where('is_active', true)->whereNull('deleted_at')
                ),
            ],
            'customer_note' => ['nullable', 'string', 'max:1000'],
            'payment_method' => [
                'required',
                Rule::in(array_keys(app(PaymentGatewayManager::class)->enabled())),
            ],
            'idempotency_key' => ['required', 'string', 'max:64'],
            'express' => ['boolean'],
        ];
    }

    /**
     * Whether the submitted shipping_method_id resolves to a local_pickup
     * method. This is a cheap hint used only to decide which fields the
     * request should require — the authoritative check happens again in
     * OrderPlacementService::place() against the address/subtotal-eligible
     * method set (never trust this alone for order placement).
     */
    private function isPickupMethod(): bool
    {
        if ($this->isPickupMethod !== null) {
            return $this->isPickupMethod;
        }

        $methodId = $this->input('shipping_method_id');

        return $this->isPickupMethod = $methodId !== null
            && ShippingZoneMethod::where('id', $methodId)->where('method_type', 'local_pickup')->exists();
    }
}
