<?php

declare(strict_types=1);

namespace App\Http\Requests\Admin;

use Illuminate\Foundation\Http\FormRequest;

class UpdateShippingZoneRequest extends FormRequest
{
    public function authorize(): bool
    {
        return $this->user()->can('update', $this->route('zone'));
    }

    /** @return array<string, mixed> */
    public function rules(): array
    {
        return [
            'name' => ['required', 'string', 'max:255'],
            'regions' => ['required', 'array', 'min:1'],
            'regions.*' => ['string', 'max:50', 'regex:/^[A-Z]{2}(:[A-Z0-9 ]{1,47})?$/'],
            'sort_order' => ['nullable', 'integer', 'min:0'],
        ];
    }
}
