import { Label } from "../../components/ui/label";
import { Input } from "../../components/ui/input";
import { Button } from "../../components/ui/button";
import React from "react";
import { Loader2 } from "lucide-react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { registerAdminSchema, type RegisterAdmin } from "../types/auth";

export default function AdminHome() {
    const { register, handleSubmit, formState: { errors } } = useForm<RegisterAdmin>({
        resolver: zodResolver(registerAdminSchema),
        mode: "onChange",
    });
    const [loading, setLoading] = React.useState(false);

    const handleRegister = async (data: RegisterAdmin) => {
        setLoading(true);
        try {
            if (data.password !== data.confirmPassword) {
                console.log("Passwords don't match");
                return;
            }
            console.log(data);
        } catch (error) {
            console.error(error);
        } finally {
            setLoading(false);
        }
    };

    return (
        <>
            <div className="w-full h-screen flex justify-center items-center">
                <div className="w-1/3 h-auto rounded-xl border border-zinc-500/20 p-5 flex justify-start items-center flex-col space-y-2.5">
                    <h1 className="text-lg">Create your admin account</h1>
                    <form onSubmit={handleSubmit(handleRegister)} className="w-full flex justify-center items-center flex-col gap-y-2 space-y-1.5 ">
                        <div className="w-full h-auto space-y-1.5 flex justify-center items-start flex-col">
                            <Label>Username</Label>
                            <Input
                                {...register("username")}
                                placeholder="Enter your username here"
                                type="text"
                                className="h-9"
                            />
                            {errors.username && (
                                <p className="text-xs text-red-500" >
                                    {errors.username.message}
                                </p>
                            )}
                        </div>
                        <div className="w-full h-auto space-y-1.5 flex justify-center items-start flex-col">
                            <Label>Password</Label>
                            <Input
                                {...register("password")}
                                placeholder="Enter password here"
                                type="text"
                                className="h-9"
                                autoComplete="off"
                            />
                            {errors.password && (
                                <p className="text-xs text-red-500" >
                                    {errors.password.message}
                                </p>
                            )}
                        </div>
                        <div className="w-full h-auto space-y-1.5 flex justify-center items-start flex-col">
                            <Label>Confirm password</Label>
                            <Input
                                {...register("confirmPassword")}
                                placeholder="Repeat your password here"
                                type="text"
                                className="h-9"
                                autoComplete="off"
                            />
                            {errors.password && (
                                <p className="text-xs text-red-500" >
                                    {errors.password.message}
                                </p>
                            )}
                        </div>
                        <Button
                            type="submit"
                            disabled={loading}
                            className="w-full h-9 flex justify-center items-center"
                        >
                            {loading ? (
                                <span className="animate-spin">
                                    <Loader2 />
                                </span>
                            ) : (
                                "Creating account"
                            )}
                        </Button>
                    </form>
                </div>
            </div>
        </>
    );
}
