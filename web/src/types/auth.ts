import { z } from "zod";

export const registerAdminSchema = z.object({
    username: z.string().min(1, "username is required").regex(/^[a-zA-Z][a-zA-Z0-9_]{2,19}$/, "Only letters, numbers, and underscores"),
    password: z.string().min(6, "Password must be 6 character"),
    confirmPassword: z.string().min(6, "Confirm password must be 6 character")
}).refine((data) => data.password === data.confirmPassword, {
    message: "Password does not match",
    path: ["confirmPassword"]
});

export type RegisterAdmin = z.infer<typeof registerAdminSchema>;
