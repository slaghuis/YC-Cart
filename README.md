# YC-Cart
Shopping Cart service for the Yellow Bus e-Commerce solution

Manages the mutable state of a user’s cart: items added, quantities, temporary selections, saved carts, abandoned carts.
Needs to support operations like add/remove item, update quantity, view cart, persist cart across sessions.
Often tied to user identity and can live for hours or days before checkout.
Can integrate with Pricing and Inventory to show current prices and availability, but doesn’t finalize anything.


Depends on:
- Products API
- Pricing API
- Images API
- Gateway
