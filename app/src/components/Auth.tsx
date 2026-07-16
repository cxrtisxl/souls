import { GoogleLogoIcon } from "@phosphor-icons/react";
import { Button } from "./button/Button";
import { useAuth } from "@/store/auth";

export function Auth() {
    const auth = useAuth((state) => state.auth);

    return (
        <>
            <Button
                text="Login With Google"
                Icon={GoogleLogoIcon}
                variant="primary"
                onClick={() => auth("oauth_google")} />
        </>
    );
}