# Messaging Frontend Specification

## 1. Overview

The Messaging Frontend allows users to communicate privately (Direct Messages) or in groups. It supports text messages initially, with future support for images/attachments.

## 2. Backend API Analysis

Base URL: `/api/v1/messaging`

### Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/conversations` | List all conversations |
| POST | `/conversations/direct` | Start a DM with a user |
| GET | `/conversations/:id` | Get details (participants) |
| GET | `/conversations/:id/messages` | Get message history |
| POST | `/conversations/:id/messages` | Send a message |
| POST | `/conversations/:id/read` | Mark as read |

## 3. User Stories

1. **Inbox**: As a user, I want to see a list of my conversations to access chats easily.
2. **Direct Message**: As a user, I want to start a private chat with another user.
3. **Chat**: As a user, I want to send and receive text messages.
4. **Read Status**: As a user, I want to know when I have unread messages.

## 4. Frontend Architecture

### Directory Structure

```
client/
├── domain/messaging/
│   ├── types/               # Conversation, Message, Participant
│   ├── services/            # messagingService
│   └── hooks/               # useConversations, useChat
├── components/messaging/
│   ├── ConversationItem.tsx # List item in inbox
│   ├── MessageBubble.tsx    # Chat bubble (sent/received)
│   └── ChatInput.tsx        # Text input bar
└── app/messaging/           # Screens (Modal based or Stack)
    ├── index.tsx            # Inbox (potentially a tab or top level)
    ├── [conversationId].tsx # Chat Room
    └── new.tsx              # New Conversation (User Search)
```

**Note**: The main navigation is 5 tabs. Messaging isn't one of them. It should likely be accessible via the **Header Bell** or a new icon in the header, or a floating action button on Social. For now, we will add a **Message Icon** to the Social screen header or Home header to access the `Inbox`.

## 5. Architecture & Layout

### Directory Structure

```
client/
├── domain/messaging/
│   ├── types/               # Conversation, Message, Participant
│   ├── services/            # messagingService
│   └── hooks/               # useConversations, useChat
├── components/messaging/
│   ├── ConversationItem.tsx # List item in inbox
│   ├── MessageBubble.tsx    # Chat bubble (sent/received)
│   └── ChatInput.tsx        # Text input bar
└── app/messaging/           # Screens via Stack (not Tabs)
    ├── _layout.tsx          # Stack Navigator
    ├── index.tsx            # Inbox
    ├── [id].tsx             # Chat Room
    └── new.tsx              # New Conversation (User Search)
```

### Entry Point

- **Global Header**: Add a Chat icon to the main header in `app/(tabs)/_layout.tsx` (or specifically Social/Home tabs) targeting `/messaging`.

### Real-Time Strategy

- Use `core/websocket/websocket.ts` manager.
- **Events**:
  - `message.new`: Trigger refetch of chat history or append to list.
  - `conversation.read`: Update unread status.

## 6. MVP Scope

- **Inbox**: List with calculated unread status (compare `last_message_at` vs `last_read_at`).
- **Chat**: Real-time text messaging via WebSocket events.
- **New DM**: Search -> Check if exists (Redirect) OR Create New.
- **No Groups** (MVP: Direct Messages only).

## 7. Verification Plan

- Check Inbox loads.
- Start a new conversation (Verify redirect if exists).
- Send a message -> Verify it appears instantly locally.
- Receive a message -> Verify WebSocket event updates UI.
- Verify Inbox updates "Last Message" preview.
