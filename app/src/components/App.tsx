import { useAuth } from "@/store/auth";
import { useEffect, type ReactNode } from "react";

export function App({ children }: { children: ReactNode }) {
    const refresh = useAuth((state) => state.refresh);

    useEffect(() => {
        refresh();
    }, []);

    return (
        <>
            {children}
        </>
    );
}