# Quester API Documentation

Base URL: `https://api.quester.app/api/v1`

## Authentication

All protected endpoints require a Bearer token in the Authorization header:

```
Authorization: Bearer <access_token>
```

### Endpoints

#### Register

```http
POST /auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "user": {
      "id": "uuid",
      "email": "user@example.com",
      "first_name": "John",
      "last_name": "Doe"
    },
    "access_token": "eyJ...",
    "refresh_token": "eyJ...",
    "expires_at": "2024-01-01T00:00:00Z"
  }
}
```

#### Login

```http
POST /auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

#### Google OAuth

```http
POST /auth/google
Content-Type: application/json

{
  "id_token": "eyJ..."
}
```

#### Apple Sign In

```http
POST /auth/apple
Content-Type: application/json

{
  "identity_token": "eyJ...",
  "first_name": "John",
  "last_name": "Doe"
}
```

#### Forgot Password

```http
POST /auth/forgot-password
Content-Type: application/json

{
  "email": "user@example.com"
}
```

#### Reset Password

```http
POST /auth/reset-password
Content-Type: application/json

{
  "token": "reset-token",
  "password": "newpassword123"
}
```

#### Refresh Token

```http
POST /auth/refresh
Content-Type: application/json

{
  "refresh_token": "eyJ..."
}
```

---

## Quests

#### List Quests

```http
GET /quests?page=1&page_size=20
Authorization: Bearer <token>
```

#### Get Quest Details

```http
GET /quests/:id
Authorization: Bearer <token>
```

#### Enroll in Quest

```http
POST /quests/:id/enroll
Authorization: Bearer <token>
```

#### Get Progress

```http
GET /quests/:id/progress
Authorization: Bearer <token>
```

#### Complete Step

```http
POST /quests/:quest_id/steps/:step_id/complete
Authorization: Bearer <token>
Content-Type: application/json

{
  "answer": "optional answer for quiz steps"
}
```

---

## Gamification

#### Get XP Summary

```http
GET /gamification/xp
Authorization: Bearer <token>
```

**Response:**

```json
{
  "success": true,
  "data": {
    "total_xp": 1500,
    "level": 5,
    "level_name": "Explorer",
    "xp_to_next_level": 500,
    "progress_percentage": 75
  }
}
```

#### Get Badges

```http
GET /gamification/badges
Authorization: Bearer <token>
```

#### Get Leaderboard

```http
GET /gamification/leaderboard?type=weekly&page=1&page_size=50
Authorization: Bearer <token>
```

---

## LMS (Learning)

#### List Courses

```http
GET /lms/courses?category=programming&page=1
Authorization: Bearer <token>
```

#### Get Course Details

```http
GET /lms/courses/:id
Authorization: Bearer <token>
```

#### Enroll in Course

```http
POST /lms/courses/:id/enroll
Authorization: Bearer <token>
```

#### Get Lesson

```http
GET /lms/courses/:course_id/lessons/:lesson_id
Authorization: Bearer <token>
```

#### Complete Lesson

```http
POST /lms/courses/:course_id/lessons/:lesson_id/complete
Authorization: Bearer <token>
```

#### Submit Assessment

```http
POST /lms/assessments/:id/submit
Authorization: Bearer <token>
Content-Type: application/json

{
  "answers": [
    {"question_id": "uuid", "answer": "A"},
    {"question_id": "uuid", "answer": "B"}
  ]
}
```

---

## Social

#### Create Post

```http
POST /social/posts
Authorization: Bearer <token>
Content-Type: application/json

{
  "content": "Hello world!",
  "images": ["https://..."]
}
```

#### Get Feed

```http
GET /social/feed?page=1&page_size=20
Authorization: Bearer <token>
```

#### Like Post

```http
POST /social/posts/:id/like
Authorization: Bearer <token>
```

#### Comment on Post

```http
POST /social/posts/:id/comments
Authorization: Bearer <token>
Content-Type: application/json

{
  "content": "Great post!"
}
```

#### Follow User

```http
POST /social/users/:id/follow
Authorization: Bearer <token>
```

---

## Marketplace

#### List Products

```http
GET /marketplace/products?category=books&min_price=0&max_price=1000
Authorization: Bearer <token>
```

#### Get Product

```http
GET /marketplace/products/:id
Authorization: Bearer <token>
```

#### Add to Cart

```http
POST /marketplace/cart/items
Authorization: Bearer <token>
Content-Type: application/json

{
  "product_id": "uuid",
  "quantity": 1
}
```

#### Get Cart

```http
GET /marketplace/cart
Authorization: Bearer <token>
```

#### Create Order

```http
POST /marketplace/orders
Authorization: Bearer <token>
```

---

## Messaging

#### List Conversations

```http
GET /messaging/conversations?page=1
Authorization: Bearer <token>
```

#### Create Direct Message

```http
POST /messaging/conversations/direct
Authorization: Bearer <token>
Content-Type: application/json

{
  "user_id": "uuid"
}
```

#### Send Message

```http
POST /messaging/conversations/:id/messages
Authorization: Bearer <token>
Content-Type: application/json

{
  "content": "Hello!",
  "message_type": "text"
}
```

#### Get Messages

```http
GET /messaging/conversations/:id/messages?page=1
Authorization: Bearer <token>
```

---

## Streaming

#### List Live Streams

```http
GET /streaming/live?page=1
Authorization: Bearer <token>
```

#### Get Stream Details

```http
GET /streaming/streams/:id
Authorization: Bearer <token>
```

#### Send Heartbeat (for watch time tracking)

```http
POST /streaming/streams/:id/heartbeat
Authorization: Bearer <token>
```

#### List VODs

```http
GET /streaming/vods?page=1
Authorization: Bearer <token>
```

---

## Notifications

#### List Notifications

```http
GET /notifications?page=1&page_size=50
Authorization: Bearer <token>
```

#### Get Unread Count

```http
GET /notifications/unread-count
Authorization: Bearer <token>
```

#### Mark as Read

```http
POST /notifications/:id/read
Authorization: Bearer <token>
```

#### Mark All Read

```http
POST /notifications/read-all
Authorization: Bearer <token>
```

#### Update Preferences

```http
PUT /notifications/preferences
Authorization: Bearer <token>
Content-Type: application/json

{
  "push_enabled": true,
  "email_enabled": false,
  "in_app_enabled": true
}
```

---

## Error Response Format

All errors follow this format:

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Email is required"
  }
}
```

### Common Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `VALIDATION_ERROR` | 400 | Invalid input |
| `UNAUTHORIZED` | 401 | Missing or invalid token |
| `FORBIDDEN` | 403 | Insufficient permissions |
| `NOT_FOUND` | 404 | Resource not found |
| `CONFLICT` | 409 | Resource already exists |
| `INTERNAL_ERROR` | 500 | Server error |

---

## Rate Limiting

- **Unauthenticated**: 30 requests/minute
- **Authenticated**: 300 requests/minute
- **Upload endpoints**: 10 requests/minute

Headers included in response:

```
X-RateLimit-Limit: 300
X-RateLimit-Remaining: 299
X-RateLimit-Reset: 1640000000
```

---

## WebSocket

Connect to real-time notifications:

```javascript
const ws = new WebSocket('wss://api.quester.app/ws/notifications');

ws.onopen = () => {
  ws.send(JSON.stringify({
    type: 'auth',
    token: 'your-access-token'
  }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  // Handle notification
};
```

---

## Multi-Tenancy

All requests are scoped to a tenant. The tenant is determined by:

1. **Subdomain**: `tenant1.quester.app`
2. **Header**: `X-Tenant-ID: <tenant-uuid>`
3. **Default**: Uses `DEFAULT_TENANT_ID` from config

All data is isolated between tenants.
