import { getAccount } from "@/services/api/api";
import { useEffect, useState } from "react";

export function Account() {
    const [account, setAcc] = useState({})

    useEffect(() => {
        const getAcc = async () => {
            const acc = await getAccount()
            setAcc(acc)
        }
        getAcc()
    }, [])

    return (
        <>
            <h1>Account</h1>
            <p>
                Account: {JSON.stringify(account)}
            </p>
        </>
    );
}