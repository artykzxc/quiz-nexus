import { z } from 'zod';
export const questionSchema = z.object({question:z.string().trim().min(1).max(500), options:z.array(z.string().trim().min(1).max(500)).min(2).max(12), correct:z.number().int().min(0), shuffle:z.boolean().optional()}).refine(q=>q.correct<q.options.length,{message:'Invalid correct answer'});
export const quizSchema=z.object({title:z.string().trim().min(1).max(80),settings:z.object({question_time:z.number().min(1).max(120).default(5),answer_time:z.number().min(1).max(300).default(20),points_correct:z.number().int().min(1).max(100000).default(1000),speed_bonus:z.boolean().default(true),shuffle_options:z.boolean().default(true),max_players:z.number().int().min(1).max(1000).nullable().optional()}).default({question_time:5,answer_time:20,points_correct:1000,speed_bonus:true,shuffle_options:true}),questions:z.array(questionSchema).min(1).max(500)});
export type Quiz=z.infer<typeof quizSchema>;
export type Question=z.infer<typeof questionSchema>;
export type SavedQuiz=Quiz & {id:string;updatedAt:string};
