import { z } from "zod";

export const loginSchema = z.object({
  email: z.string().trim().email("Informe um e-mail válido."),
  password: z
    .string()
    .min(8, "A senha deve ter no mínimo 8 caracteres.")
    .max(128, "A senha deve ter no máximo 128 caracteres.")
    .refine((v) => /\p{L}/u.test(v) && /\d/.test(v), {
      message: "A senha deve conter pelo menos uma letra e um número.",
    }),
});

export const registerSchema = z.object({
  displayName: z
    .string()
    .trim()
    .min(2, "Informe seu nome com pelo menos 2 caracteres.")
    .max(80, "O nome deve ter no máximo 80 caracteres."),
  email: z.string().trim().email("Informe um e-mail válido."),
  password: z
    .string()
    .min(8, "A senha deve ter no mínimo 8 caracteres.")
    .max(128, "A senha deve ter no máximo 128 caracteres.")
    .refine((v) => /\p{L}/u.test(v) && /\d/.test(v), {
      message: "A senha deve conter pelo menos uma letra e um número.",
    }),
  acceptedTerms: z.boolean().refine((v) => v === true, {
    message: "É necessário concordar com os termos de uso e política de privacidade.",
  }),
});

export type LoginFormValues = z.infer<typeof loginSchema>;
export type RegisterFormValues = z.infer<typeof registerSchema>;
