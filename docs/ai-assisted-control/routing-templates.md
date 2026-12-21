# Member-owned routing templates

AI assisted control provides read-only inspection of global and member-owned routing templates via `GET /routing/templates`.

- `revision`: optimistic concurrency revision shared with the member's encrypted DIY document.
- `templates`: member-owned templates (`scope: "member"`).
- `globalTemplates`: read-only platform templates (`scope: "global"`).

Creating, updating, and deleting custom member routing templates requires a signed human member session under **Advanced Features → DIY Center** (`/advanced/diy`) in the Telegram Mini App. Server-side validation checks syntax, RE2 regular expressions, GeoSite existence, IP/CIDR restrictions, port ranges, and Xray compile validity before accepting any change.
