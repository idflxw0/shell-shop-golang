-- The payment at the payment provider (a Stripe PaymentIntent id); NULL for orders without one.
ALTER TABLE orders ADD COLUMN payment_ref TEXT;
