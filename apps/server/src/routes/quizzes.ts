import type { FastifyInstance } from 'fastify';
import { mkdir, readFile, readdir, writeFile, rename, unlink } from 'node:fs/promises';
import { randomUUID } from 'node:crypto';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { quizSchema, type SavedQuiz } from '@nexus/protocol';
const dir=fileURLToPath(new URL('../../../../data/quizzes/',import.meta.url));
const valid=(id:string)=>/^[0-9a-f-]{36}$/.test(id);
const path=(id:string)=>join(dir,id+'.json');
async function load(id:string):Promise<SavedQuiz|null>{if(!valid(id))return null;try{return JSON.parse(await readFile(path(id),'utf8')) as SavedQuiz;}catch(e){if((e as NodeJS.ErrnoException).code==='ENOENT')return null;throw e;}}
async function save(q:SavedQuiz){const tmp=join(dir,randomUUID()+'.tmp');await writeFile(tmp,JSON.stringify(q,null,2));await rename(tmp,path(q.id));return q;}
export async function quizRoutes(app:FastifyInstance){await mkdir(dir,{recursive:true});
app.get('/api/quizzes',async()=>{const names=await readdir(dir);const items=await Promise.all(names.filter(n=>n.endsWith('.json')).map(n=>load(n.slice(0,-5))));return items.filter((q):q is SavedQuiz=>q!==null).sort((a,b)=>b.updatedAt.localeCompare(a.updatedAt));});
app.get<{Params:{id:string}}>('/api/quizzes/:id',async(req,reply)=>{const q=await load(req.params.id);return q??reply.code(404).send({error:'Not found'});});
app.post('/api/quizzes',async(req,reply)=>{const p=quizSchema.safeParse(req.body);if(!p.success)return reply.code(400).send({error:p.error.message});return reply.code(201).send(await save({...p.data,id:randomUUID(),updatedAt:new Date().toISOString()}));});
app.put<{Params:{id:string}}>('/api/quizzes/:id',async(req,reply)=>{if(!await load(req.params.id))return reply.code(404).send({error:'Not found'});const p=quizSchema.safeParse(req.body);if(!p.success)return reply.code(400).send({error:p.error.message});return save({...p.data,id:req.params.id,updatedAt:new Date().toISOString()});});
app.delete<{Params:{id:string}}>('/api/quizzes/:id',async(req,reply)=>{if(!await load(req.params.id))return reply.code(404).send({error:'Not found'});await unlink(path(req.params.id));return {ok:true};});}
