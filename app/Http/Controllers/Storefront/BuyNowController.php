<?php

declare(strict_types=1);

namespace App\Http\Controllers\Storefront;

use App\Domain\Addons\Exceptions\AddonValidationException;
use App\Domain\Cart\Exceptions\CartException;
use App\Domain\Cart\Services\CartService;
use App\Domain\Inventory\Exceptions\InsufficientStockException;
use App\Http\Controllers\Controller;
use App\Http\Requests\Storefront\BuyNowRequest;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Str;

/**
 * Express single-item checkout entry point ("Buy Now").
 *
 * Validates and adds exactly one product (+ optional variation/add-ons) to an
 * isolated express cart — never the shopper's real shopping cart — then hands
 * off to the existing /checkout flow in "express" mode. CheckoutController
 * resolves the express cart instead of the standard one for the remainder of
 * that flow (see CheckoutController::resolveCheckoutCart()).
 */
class BuyNowController extends Controller
{
    public function __construct(
        private readonly CartService $cartService,
    ) {}

    public function store(BuyNowRequest $request): RedirectResponse
    {
        if (! config('commerce.buy_now.enabled')) {
            abort(404);
        }

        $token = $this->expressToken($request, create: true);
        $cart = $this->cartService->resolveExpress($request->user(), $token, create: true);

        // Only one express intent may be in flight at a time — replace any
        // stale line from a previous, abandoned Buy Now attempt.
        $this->cartService->clear($cart);

        try {
            $this->cartService->add(
                $cart,
                $request->integer('product_id'),
                $request->integer('quantity'),
                $request->integer('variation_id') ?: null,
                $request->input('addon_option_ids', []),
            );
        } catch (InsufficientStockException $e) {
            return back()->with('error', 'Sorry, there is not enough stock available.');
        } catch (AddonValidationException $e) {
            return back()->with('error', $e->getMessage());
        } catch (CartException $e) {
            return back()->with('error', $e->getMessage());
        }

        $request->session()->put('checkout_mode', 'express');

        return redirect()->route('checkout.index');
    }

    /**
     * Read (or generate) the opaque express-cart session token. Deliberately
     * a distinct session key from the standard cart's 'cart_token' so the two
     * carts never collide (CartService::resolveExpress() also scopes by
     * type='express', so this is belt-and-suspenders isolation).
     */
    private function expressToken(Request $request, bool $create = false): ?string
    {
        $token = $request->session()->get('express_cart_token');

        if ($token !== null) {
            return (string) $token;
        }

        if (! $create) {
            return null;
        }

        $token = Str::ulid()->toString();
        $request->session()->put('express_cart_token', $token);

        return $token;
    }
}
