<?php

declare(strict_types=1);

namespace App\Http\Requests\Admin;

use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

class UpdateShippingZoneMethodRequest extends FormRequest
{
    public function authorize(): bool
    {
        return $this->user()->can('update', $this->route('zone'));
    }

    /** @return array<string, mixed> */
    public function rules(): array
    {
        return [
            'method_type' => ['required', Rule::in(['flat_rate', 'free_shipping', 'local_pickup'])],
            'title' => ['required', 'string', 'max:255'],
            'cost' => ['required', 'integer', 'min:0'],
            'conditions' => ['nullable', 'array'],
            'conditions.min_order_amount' => ['nullable', 'integer', 'min:0'],
            'is_active' => ['boolean'],
            'sort_order' => ['nullable', 'integer', 'min:0'],
        ];
    }
}
