import { quizRoutes } from './routes/quizzes';
import Fastify from 'fastify';
import fastifyStatic from '@fastify/static';
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const app = Fastify({ logger: true });
app.get('/api/health', async () => ({ status: 'ok', version: '2.0.0-alpha.1' }));
await app.register(quizRoutes);
const dist = fileURLToPath(new URL('../../web/dist/', import.meta.url));
if (existsSync(dist)) {
  await app.register(fastifyStatic, { root: dist });
  app.setNotFoundHandler((request, reply) => {
    if (request.method === 'GET' && !request.url.startsWith('/api/') && !request.url.startsWith('/assets/')) return reply.sendFile('index.html');
    return reply.code(404).send({ error: 'Not found' });
  });
}
await app.listen({ host: '0.0.0.0', port: Number(process.env.PORT ?? 8787) });
