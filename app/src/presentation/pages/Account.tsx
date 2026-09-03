import { useUser } from "@/entities/user"
import { useLoginFlow } from "@/flows";

import { Button } from "@/presentation/components/button";
import { Header } from "@/presentation/views";
import { useAuth } from "@/states/auth";
import { DoorIcon } from "@phosphor-icons/react";
import { useEffect } from "react";
import { useNavigate } from "react-router";

export function Account() {
    const isLoading = useLoginFlow((s) => s.active);
    const isAuthorized = useAuth((s) => s.authorized);
    const user = useUser();
    const logout = useAuth((s) => s.logout);
    const navigate = useNavigate();

    useEffect(() => {
        if (!isAuthorized) {
            navigate("/login");
        }
    }, [isAuthorized])

    return (
        <>
            <Header />
            {isLoading ? <></> :
                <>
                    <h1 className="text-4xl underline">Account</h1>
                    <p>
                        id: {user.id}<br />
                        email: {user.email}<br />
                        created: {user.created}<br />
                        err: {user.error?.message}
                    </p>
                    <Button
                        text="Logout"
                        Icon={DoorIcon}
                        variant="secondary"
                        onClick={() => logout()} />
                </>
            }
        </>
    )
}