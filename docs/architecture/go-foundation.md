# Go backend foundation

The admin gateway binds to loopback port 8787; the player gateway binds to port 8788 on all interfaces. Both currently expose only GET /api/health. No tunnel is started. Administrative authentication and origin checks must be implemented before adding privileged operations. The TypeScript implementation remains unchanged. Stop the old Fastify server before running Go. Future WebSocket connections need explicit lifecycle management beyond HTTP shutdown.
