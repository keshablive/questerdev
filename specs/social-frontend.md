# Social Frontend Specification

## 1. Overview

The Social Frontend provides a community hub where users can share updates, view a feed of activity, interact with posts (like/comment), and follow other users. It aims to increase engagement through social accountability and community building.

## 2. Backend API Analysis

Base URL: `/api/v1/social`

### Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/posts` | Get global feed (paginated) |
| POST | `/posts` | Create a new post |
| GET | `/posts/:id` | Get post details |
| PUT | `/posts/:id` | Update a post |
| DELETE | `/posts/:id` | Delete a post |
| GET | `/posts/:postId/comments` | List comments for a post |
| POST | `/posts/:postId/comments` | Add a comment |
| POST | `/posts/:postId/like` | Toggle like on a post |
| POST | `/comments/:commentId/like` | Toggle like on a comment |
| GET | `/users/:userId/posts` | Get posts by specific user |
| POST | `/users/:userId/follow` | Follow a user |
| DELETE | `/users/:userId/follow` | Unfollow a user |
| GET | `/users/:userId/followers` | Get followers list |
| GET | `/users/:userId/following` | Get following list |
| GET | `/users/:userId/follow-counts` | Get follower/following counts |

## 3. User Stories

1. **Feed**: As a user, I want to see a feed of posts from the community so I can stay updated.
2. **Create Post**: As a user, I want to create a post with text and optional images to share my thoughts.
3. **Interact**: As a user, I want to like and comment on posts to engage with others.
4. **Profiles**: As a user, I want to view other users' profiles and see their posts.
5. **Follow**: As a user, I want to follow interesting users to see more of their content.

## 4. Frontend Architecture

### Directory Structure

```
client/
├── domain/social/           # Domain Layer
│   ├── types/               # TypeScript interfaces (Post, Comment, etc.)
│   ├── services/            # API services (socialService)
│   └── hooks/               # React hooks (useFeed, useSocialActions)
├── components/social/       # UI Components
│   ├── PostCard.tsx         # Feed item
│   ├── CommentList.tsx      # Comment thread
│   ├── CreatePostModal.tsx  # Post creation
│   └── UserCard.tsx         # For follow lists
└── app/(tabs)/social/       # Screens
    ├── index.tsx            # Main Feed
    ├── [postId].tsx         # Post Detail & Comments
    └── user/[userId].tsx    # User Profile (public view)
```

### Components

- **PostCard**: Displays user info, content, like/comment counts, and action buttons.
- **CommentRow**: Displays a single comment with user info and like button.
- **CreatePost**: Input area with text and basic image picker (if time permits) or strictly text for MVP.
- **SocialProfile**: Header for user profile showing stats (posts, followers, following) and Follow/Unfollow button.

## 5. MVP Scope (for this task)

- **Feed**: Global feed only (simplest).
- **Posts**: Text-only posts initially (media handling adds complexity with uploaders).
- **Likes**: Optimistic UI updates.
- **Comments**: Single level (no nested replies yet, though backend supports it).
- **Navigation**: Feed -> Post Detail -> User Profile.

## 6. Verification Plan

- Check Feed loads.
- Create a post and verify it appears.
- Like a post and verify count updates.
- Comment on a post and verify it appears.
- Navigate to a user profile and verify stats load.
