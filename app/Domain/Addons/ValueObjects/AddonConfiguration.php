<?php

declare(strict_types=1);

namespace App\Domain\Addons\ValueObjects;

/**
 * An immutable, validated collection of a shopper's add-on selections for a
 * single cart/order line. Produced only by AddonConfigurationValidator (or
 * rehydrated from a stored snapshot) — never constructed from raw client
 * input, so every SelectedAddon it holds is already database-sourced.
 */
final readonly class AddonConfiguration
{
    /** @param list<SelectedAddon> $selections */
    public function __construct(public array $selections) {}

    public static function empty(): self
    {
        return new self([]);
    }

    public function isEmpty(): bool
    {
        return $this->selections === [];
    }

    /** Sum of every selection's price_delta, in integer minor units. */
    public function totalPriceDelta(): int
    {
        return array_sum(array_map(
            fn (SelectedAddon $s): int => $s->priceDelta,
            $this->selections,
        ));
    }

    /**
     * Canonical, order-independent identity for this configuration: the
     * selected option ids, sorted ascending and sha256-hashed. An empty
     * configuration always yields the empty string so it can be treated as
     * equivalent to a NULL/absent stored fingerprint by callers.
     */
    public function fingerprint(): string
    {
        if ($this->isEmpty()) {
            return '';
        }

        $optionIds = array_map(fn (SelectedAddon $s): int => $s->optionId, $this->selections);
        sort($optionIds);

        return hash('sha256', implode(',', $optionIds));
    }

    /** @return list<array<string, mixed>> */
    public function toSnapshot(): array
    {
        return array_map(
            fn (SelectedAddon $s): array => $s->toArray(),
            $this->selections,
        );
    }

    /** @param list<array<string, mixed>>|null $rows */
    public static function fromSnapshot(?array $rows): self
    {
        if ($rows === null || $rows === []) {
            return self::empty();
        }

        return new self(array_map(
            fn (array $row): SelectedAddon => SelectedAddon::fromArray($row),
            $rows,
        ));
    }
}
