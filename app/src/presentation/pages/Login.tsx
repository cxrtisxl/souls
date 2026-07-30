import { useAuth } from "@/states/auth";
import { useEffect } from "react";
import { useNavigate } from "react-router";
import { AuthOptionsBlock, Header, LoginLoader } from "@/presentation/views";

export function Login() {
    const isAuthorized = useAuth((s) => s.authorized);
    let navigate = useNavigate();

    useEffect(() => {
        if (isAuthorized) {
            navigate("/discover")
        }
    }, [isAuthorized]);

    return (
        <>
            <Header />
            <h1 className="text-4xl underline">Login</h1>
            <LoginLoader>
                <AuthOptionsBlock />
            </LoginLoader>
        </>
    )
}