# Vortex 3D — Payment and order policy (drafted 2026-12-24, approved by Pablo as a draft)

Customer-facing text is Spanish (Costa Rica, voseo). This file is the single source; the Seller front end keeps the same text in one constant.

## Rules (Pablo, 2026-12-24)
1. Orders are registered directly in the Vortex Seller app (order code VX-YYMMDD-NNN). Public contact number: **8844-3317** (Pablo's personal number, WhatsApp/phone).
2. Payment is by SINPE Móvil to **8844-3317**, account holder **Pablo Villalobos**. Shipping by Correos de Costa Rica.
3. Standard orders (lamps, lithophanes, anything made to order): **50% upfront to start the work; the remaining 50% when we send photos and video of the finished piece, before shipping.**
4. Keychain orders below ₡10,000: **100% upfront.**
5. Free shipping from ₡10,000 of order (for keychains that means 5 or more at ₡2,000). Below that, the customer pays shipping (worst case about ₡4,000).
6. The upfront payment is **not refundable once printing has started.**
7. The customer has **3 days** to pay the balance after receiving the photos and video. If the balance is not paid before shipping, the order is cancelled (the upfront payment is kept).
8. Nothing ships by Correos de CR until the full amount is paid.

## Customer text (Spanish)
> **Cómo se paga.** Pagás el 50 % al iniciar tu pedido y el otro 50 % cuando te enviemos fotos y video del trabajo terminado, antes de mandarlo por Correos de Costa Rica. Si el saldo no se paga antes del envío, el pedido se cancela. El adelanto no se devuelve una vez que empezó la impresión. Tenés 3 días para pagar el saldo. Los pedidos de llaveros menores a ₡10,000 se pagan completos por adelantado. Pagás por SINPE Móvil al 8844-3317 a nombre de Pablo Villalobos. Envío gratis desde ₡10,000.

## Why (from the conversion analysis)
12 leads did not buy; probable causes were trust and paying 100% upfront. The 50/50 split, real photos/video before the second payment, and clear lead times address that. Confirm legal wording (consumer rights in Costa Rica for custom-made items) before publishing publicly.

## Open items
- Real photos of finished products for the store (trust).
- Confirm the balance cancellation wording and whether the upfront payment is kept on cancellation.

## Decision on payment gateways (Pablo, 2026-12-24)
For now payments are **only by SINPE Móvil**. No payment gateway and no card payments: gateways (ONVO, Tilopay, etc.) are likely to require a regularized business/tax registration, which Pablo does not have yet. The research (ONVO Pay first, Tilopay second; Stripe not available in Costa Rica) is closed for now. The chat agent and the store must NOT mention card payments, not even as "coming soon". Revisit only if Pablo asks.

## Chat-agent order flow and statuses (Pablo, 2026-12-24; proposal, nothing built yet)
Flow decided by Pablo (replaces the open "draft vs order first" question):
1. The chat agrees the order with the customer (search models, show images, official quote with no discounts, payment options: SINPE only).
2. The customer **pays first** by SINPE and **uploads the receipt** (the chat needs an upload icon). The customer also gives email and WhatsApp.
3. Only then the order is created, with status **`payment_review`** ("revisar pago") and the receipt attached.
4. Pablo looks for the payment in his SINPE history:
   - **Payment found** -> order accepted -> status `queued` (enters the production queue).
   - **Payment not found** -> order `cancelled` (reason: payment not found) and a message is sent to the customer by email/WhatsApp.
Note: Pablo's original sentence said "si no está se acepta la orden y se mete en cola"; it was read as "si está" (if the payment IS found), because the same message says an order without payment is cancelled. Confirm if that reading is wrong.

Statuses: `payment_review` -> `queued` -> `in_progress` -> `ready` (photos/video sent; for 50/50 orders the balance is requested, max 3 days) -> `shipped` -> `delivered`; any state before shipping can go to `cancelled` with a reason. The agent never says "payment confirmed", only "under review".
Still to build (see the chat-agent proposal): email and WhatsApp fields in the order and the form, receipt upload with safe storage (private folder, magic-byte check, re-encode, duplicate hash, 12-month retention to confirm), rename/extend the current statuses (today: new, confirmed, in_progress, ready, shipped, delivered, cancelled).
