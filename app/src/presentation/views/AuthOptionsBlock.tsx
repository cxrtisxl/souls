import { useAuth } from "@/states/auth";
import { GoogleLogoIcon } from "@phosphor-icons/react";
import { Button } from "@/presentation/components/button";

export function AuthOptionsBlock() {
    const auth = useAuth((state) => state.auth);

    return (
        <>
            <Button
                text="Login With Google"
                Icon={GoogleLogoIcon}
                variant="primary"
                onClick={() => auth("oauth_google")} />
        </>
    )
}