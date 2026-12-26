<?php

declare(strict_types=1);

namespace App\Http\Requests\Storefront;

use Illuminate\Foundation\Http\FormRequest;

class AddToCartRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }

    /** @return array<string, mixed> */
    public function rules(): array
    {
        return [
            'product_id' => ['required', 'integer', 'exists:products,id'],
            'quantity' => ['required', 'integer', 'min:1', 'max:999'],
            'variation_id' => ['nullable', 'integer', 'exists:product_variations,id'],
            'addon_option_ids' => ['array', 'max:50'],
            'addon_option_ids.*' => ['integer', 'distinct', 'exists:product_addon_options,id'],
        ];
    }
}
