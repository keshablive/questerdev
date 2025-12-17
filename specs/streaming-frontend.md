# Streaming Frontend Specification

## 1. Overview

The Streaming module allows users to watch live broadcasts, view past VODs, and (for approved streamers) manage their live sessions. It integrates with the Quest/Gamification system to award XP for watching content.

## 2. User Stories

### Viewers

* **Browse**: As a user, I want to see a list of currently live streams and popular VODs in a dedicated "Live" tab.
* **Watch**: As a user, I want to watch a stream with low latency.
* **Chat**: As a user, I want to chat with other viewers in real-time (Live only).
* **Interact**: As a user, I want to comment on VODs (Post-stream).
* **Earn**: As a user, I want to earn XP for watching (capped daily).
* **Offline**: As a user, I want to download VODs to watch offline.
* **Report**: As a user, I want to report inappropriate streams.
* **Notify**: As a user, I want to be notified when my favorite streamers go live.

### Streamers

* **Apply**: As a user, I want to submit an application to stream.
* **Go Live**: As a streamer, I want to get my Stream Key/URL to broadcast via OBS.
* **Manage**: As a streamer, I want to set title/description and see viewer count.

## 3. Data Requirements

### Key Entities (Frontend Mapped)

* **Stream**: `id`, `title`, `thumbnail`, `status` (live/idle), `viewerCount`, `hlsUrl`, `rtmpUrl`/`streamKey` (streamer), `chatRoomId`.
* **VOD**: `id`, `title`, `videoUrl`, `duration`, `isDownloaded` (local state).
* **Report**: `targetId`, `reason`, `description`.

### API Integrations

* `GET /streams` - List streams (live first).
* `GET /vods` - List VODs.
* `POST /streams/application` - Apply to stream.
* `POST /streams/:id/heartbeat` - XP (capped logic on backend/frontend).
* `POST /reports` - Report content.
* `GET /vods/:id/comments` - Reuse Social/Comment infrastructure if possible.

## 4. UI/UX Flow

1. **Tab/Entry**: **Dedicated "Live" Tab**.
2. **Stream List**:
    * **Live**: Badge, Thumbnail, Title.
    * **VODs**: Download button, Duration.
    * **FAB**: "Go Live" / "Status".
3. **Player View**:
    * **Video**: `expo-av`. Supports local URI (if downloaded) or Network URL.
    * **Live Mode**: Ephemeral Chat overlay, Heartbeat.
    * **VOD Mode**: Standard Comment section, Heartbeat.
    * **Actions**: Download (VOD only), Report, Follow.
4. **Streamer Dashboard**:
    * **Pending**: "Apply Now" form.
    * **Approved**: Control Panel (RTMP URL, Stream Key for OBS).

## 5. Technical Constraints

* **Playback**: `expo-av` (HLS/m3u8).
* **Broadcasting**: **External Software Only** (OBS).
* **Offline**: Use `expo-file-system` to download VODs. Track progress. Play from local file.
* **XP Cap**: 100 XP/day (Handle limit msg in UI).
* **TenantID**: Mandatory.
