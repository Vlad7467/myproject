# DarkNexus API Documentation

## Authentication
All endpoints except `/api/login` require a Bearer token in the `Authorization` header.

## Endpoints

### POST /api/login
Authenticate using crypto wallet.
- **Request**: `wallet=XMR_ADDRESS`
- **Response**: `{"token": "jwt_token", "max_users": 10}`

### POST /api/vpn/user
Create a new VPN user.
- **Response**: `{"config": "wireguard config"}`

### GET /api/vpn/stats
Get VPN usage statistics.

### POST /api/proxy/onion
Deploy a new .onion service.
- **Response**: `{"onion": "abcdef.onion"}`

### POST /api/marketing/onion/gen
Generate SEO links.
- **Request**: `{"keywords": ["shop", "drugs"]}`
- **Response**: `{"links": ["a.onion", "b.onion"]}`

### POST /api/marketing/forum/post
Post advertisement to forums.
- **Request**: `{"forum_url": "...", "title": "...", "content": "..."}`
- **Response**: `{"status": "posted"}`
