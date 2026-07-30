include .env
export

tunnel:
	@cloudflared tunnel run --token $(CLOUDFLARED_TUNNEL_TOKEN)