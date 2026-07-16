import { Auth } from "@/components/Auth";
import { useAuth } from "@/store/auth";
import { useShallow } from 'zustand/react/shallow'

export function Login() {
    const { authorized } = useAuth(
        useShallow((state) => ({ authorized: state.authorized })),
    );

    return (
        <div>
            <h1>Login</h1>
            Status: {authorized ? "authed" : "not authed"}
            <Auth />
        </div>
    )
}