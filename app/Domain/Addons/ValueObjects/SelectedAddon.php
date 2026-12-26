<?php

declare(strict_types=1);

namespace App\Domain\Addons\ValueObjects;

/**
 * A single validated add-on selection, snapshotted from the database at the
 * time it was chosen. Every field is a copy — never a live reference — so a
 * later edit or deletion of the underlying ProductAddonOption cannot alter
 * an already-recorded cart line or order item.
 */
final readonly class SelectedAddon
{
    public function __construct(
        public int $groupId,
        public int $optionId,
        public string $groupName,
        public string $optionLabel,
        public ?string $optionSku,
        /** Integer minor units; may be negative. */
        public int $priceDelta,
        public ?int $linkedProductId,
    ) {}

    /** @return array<string, mixed> */
    public function toArray(): array
    {
        return [
            'group_id' => $this->groupId,
            'option_id' => $this->optionId,
            'group_name' => $this->groupName,
            'option_label' => $this->optionLabel,
            'option_sku' => $this->optionSku,
            'price_delta' => $this->priceDelta,
            'linked_product_id' => $this->linkedProductId,
        ];
    }

    /** @param array<string, mixed> $data */
    public static function fromArray(array $data): self
    {
        return new self(
            groupId: (int) $data['group_id'],
            optionId: (int) $data['option_id'],
            groupName: (string) $data['group_name'],
            optionLabel: (string) $data['option_label'],
            optionSku: isset($data['option_sku']) ? (string) $data['option_sku'] : null,
            priceDelta: (int) $data['price_delta'],
            linkedProductId: isset($data['linked_product_id']) ? (int) $data['linked_product_id'] : null,
        );
    }
}
