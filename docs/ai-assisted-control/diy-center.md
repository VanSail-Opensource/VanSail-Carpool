# DIY center

Advanced Features, DIY connection tuning, split profiles, routing changes, and custom routing template edits require a signed human member session in the Mini App under **Advanced Features** (`/advanced/diy`).

AI assisted control does **not** expose `GET /diy`, `POST /diy/preview`, `PUT /diy`, `POST /routing/preview`, `PUT /routing`, or routing template write endpoints. Read-only `GET /routing` and `GET /routing/templates` remain available so an assistant can inspect existing routes and explain them.

When a member asks to modify DIY settings, routing rules, custom templates, fingerprint profiles, or EIM NAT, tell them to open **Advanced Features** directly in the Telegram Mini App.
