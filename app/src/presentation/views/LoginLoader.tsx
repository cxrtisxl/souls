import { useLoginFlow } from "@/flows";
import type { ReactNode } from "react";

export function LoginLoader({ children }: { children: ReactNode }) {
    const isLogging = useLoginFlow((s) => s.active);

    return (
        <>
            {isLogging ? <div>Loading</div> : children}
        </>
    );
}