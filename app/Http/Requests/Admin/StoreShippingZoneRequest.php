<?php

declare(strict_types=1);

namespace App\Http\Requests\Admin;

use App\Domain\Shipping\Models\ShippingZone;
use Illuminate\Foundation\Http\FormRequest;

class StoreShippingZoneRequest extends FormRequest
{
    public function authorize(): bool
    {
        return $this->user()->can('create', ShippingZone::class);
    }

    /** @return array<string, mixed> */
    public function rules(): array
    {
        return [
            'name' => ['required', 'string', 'max:255'],
            'regions' => ['required', 'array', 'min:1'],
            'regions.*' => ['string', 'max:20', 'regex:/^[A-Z]{2}(:[A-Z0-9 ]{1,10})?$/'],
            'sort_order' => ['nullable', 'integer', 'min:0'],
        ];
    }
}
