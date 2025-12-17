# Payment Integration Specification

## 1. Overview

Implement Razorpay payment gateway integration to allow users to purchase products (Marketplace) or Courses (LMS).
Support "Mock Mode" for development/testing without real credentials.

## 2. Backend Architecture

### Module: `payment` (`server/internal/modules/payment`)

Responsible for interacting with Razorpay and managing transaction records.

### Models

- **Transaction**: Records every payment attempt/success.
  - `ID`, `TenantID`, `OrderID` (Reference to Marketplace/LMS order), `GatewayDetails` (JSON), `Status` (pending, success, failed), `Amount`.

### API Endpoints (`/api/v1/payments`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/create-order` | Creates a Razorpay Order ID. |
| POST | `/verify` | Verifies signature and updates transaction status. |

### Mock Mode Logic

- If `RAZORPAY_MOCK_MODE=true` or keys are dummy:
  - `create-order`: Return `order_mock_123456`.
  - `verify`: Accept any signature as valid if order ID starts with `order_mock_`.
- Use a `PaymentProvider` interface to switch between `RazorpayProvider` and `MockProvider`.

## 3. Frontend Architecture

### Service (`client/domain/payment/services/paymentService.ts`)

- `createOrder({ orderId, amount, currency })`
- `verifyPayment({ orderId, paymentId, signature })`

### Razorpay Integration

- Use a **Mock Payment UI** on Frontend if in development/mock mode, OR use `react-native-razorpay` if possible.
- **Decision**: Since `react-native-razorpay` requires native code (not compatible with Expo Go), we will implement a **Mock Payment Modal** for the MVP/Dev environment.
- This modal will simulate the Razorpay checkout flow:
  1. Show "Pay ₹500"
  2. "Processing..."
  3. Returns success/failure callback to the main app code.

## 4. User Stories

1. **Checkout**: As a user, I want to pay for an order using UPI/Card.
2. **Success**: As a user, I want to see a confirmation screen after payment.
3. **History**: As a user, I want to see transaction history (optional for MVP).

## 5. Implementation Steps

1. **Backend**:
   - Create `payment` module.
   - Implement `PaymentProvider` (Razorpay + Mock).
   - Create `Transaction` model.
   - Expose endpoints.

2. **Frontend**:
   - Create `usePayment` hook.
   - Create `MockRazorpayModal` component.
   - Integrate with `Marketplace` checkout flow (or a test button for now).

## 6. Verification

- Use "Pay" button.
- See Mock Modal.
- Click "Success".
- Verify Backend Order is marked `paid` and Transaction is recorded.
