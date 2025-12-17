# Feature: Marketplace Frontend Implementation

## Overview

This feature implements the React Native frontend for the Marketplace module. It allows users to browse products, manage a shopping cart, place orders, and view order history. It also supports viewing classified listings. This completes the user-facing side of the Marketplace module (Backend is already complete).

## User Stories

- **As a User**, I want to browse products by category, so I can find items of interest.
- **As a User**, I want to search for products, so I can find specific items.
- **As a User**, I want to add products to my cart, so I can purchase them later.
- **As a User**, I want to view my cart and checkout, so I can complete a purchase.
- **As a User**, I want to view my order history, so I can track my purchases.
- **As a User**, I want to view classified listings, so I can see what others are selling locally.

## Acceptance Criteria

### Product Browsing

- [ ] Display a list of products with images, title, price, and category.
- [ ] Search bar to filter products by title/description.
- [ ] Category filters.
- [ ] Pull-to-refresh to update the product list.

### Product Details

- [ ] View full details of a product including description and large image.
- [ ] "Add to Cart" button.
- [ ] Infinite scroll or pagination for related products (optional).

### Shopping Cart

- [ ] View list of items in the cart.
- [ ] Update quantity of items.
- [ ] Remove items from the cart.
- [ ] Display total price.
- [ ] "Checkout" button to convert cart to order.

### Orders

- [ ] Display list of past orders with status (Pending, Shipped, etc.).
- [ ] View order details (items, total).

### Listings (Classifieds)

- [ ] Separate tab or section for Listings.
- [ ] View list of nearby or all listings.

## Affected Modules

- `client/domain/marketplace`: Main implementation location.
- `client/app/(tabs)`: Navigation integration (Marketplace tab).

## Data Requirements

- **Product**: ID, Title, Description, Price, Image, Category.
- **Cart**: List of CartItems (Product + Quantity).
- **Order**: ID, Status, Total, Items.

## API Endpoints (Existing - to be consumed)

- `GET /api/v1/marketplace/products`
- `GET /api/v1/marketplace/products/search`
- `GET /api/v1/marketplace/cart`
- `POST /api/v1/marketplace/cart/items`
- `PUT /api/v1/marketplace/cart/items/:productId`
- `DELETE /api/v1/marketplace/cart/items/:productId`
- `POST /api/v1/marketplace/orders` (Checkout)
- `GET /api/v1/marketplace/orders` (History)

## Multi-Tenancy Considerations

- All API requests will automatically include `TenantID` via the JWT token.
- The UI should not need to handle `TenantID` explicitly as it is handled by the `apiClient` and backend.

## Edge Cases

- **Out of Stock**: Handle products that cannot be added to cart.
- **Empty Cart**: Show appropriate empty state.
- **Offline**: Cache products for offline viewing (using existing `useQuery` cache).

## Open Questions

- **Payment Integration**: The backend `CreateFromCart` creates an order. Does it also initiate a payment gateway?
  - *Assumption*: For this iteration, we will implement the "Place Order" flow which creates a generic order. Payment integration (Razorpay) is a separate upcoming task.
