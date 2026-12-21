# Inspect account routing

AI assisted control provides read-only access to the member's saved routing plan via `GET /routing`.

1. Read `GET /routing` to view `plan.revision`, `templateRevision`, ordered `plan.choices`, available nodes, templates (`scope`: `"global"` or `"member"`), and endpoints.
2. Modifying routing rules (`PUT /routing`), previewing drafts (`POST /routing/preview`), and managing built-in exits (`block` / `warp`) require a signed human member session under **Advanced Features → DIY Center** (`/advanced/diy`) in the Telegram Mini App.
3. Explain any existing rule or conflict clearly and instruct the member to apply changes directly in the Mini App.
