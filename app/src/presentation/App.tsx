import { useLoginFlow } from "@/flows";
import { useEffect, type ReactNode } from "react";

export function App({ children }: { children: ReactNode }) {
    const run = useLoginFlow((s) => s.run);

    useEffect(() => { run() }, []);

    return (
        <>
            {children}
        </>
    );

}