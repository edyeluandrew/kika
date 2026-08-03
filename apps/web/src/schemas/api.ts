import { z } from "zod";

export const apiErrorSchema = z.object({
  code: z.string(),
  message: z.string(),
  details: z.unknown().nullable(),
});

export const apiResponseSchema = <T extends z.ZodTypeAny>(dataSchema: T) =>
  z.object({
    success: z.boolean(),
    data: dataSchema.nullable(),
    error: apiErrorSchema.nullable(),
    requestId: z.string(),
  });

export const healthDataSchema = z.object({
  status: z.string(),
  service: z.string(),
  version: z.string().optional(),
  startedAt: z.string().optional(),
  database: z.string().optional(),
});

export type HealthData = z.infer<typeof healthDataSchema>;
