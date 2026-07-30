import type { ReactNode } from "react";
import { useUser } from "@/entities";
import { SignInIcon, UserIcon } from "@phosphor-icons/react";
import { Button, ButtonPlaceholder } from "@/presentation/components/button";
import { Link, useNavigate } from "react-router";
import { useLoginFlow } from "@/flows";
import { useAuth } from "@/states/auth";

export function HeaderLoginAccountButton() {
    const isLoading = useLoginFlow((s) => s.active);
    const isAuthorized = useAuth((s) => s.authorized)
    const navigate = useNavigate();

    return (
        <>
            {
                isLoading ?
                    <ButtonPlaceholder /> :
                    isAuthorized ? <Button text="Account" variant="secondary" Icon={UserIcon} iconPosition="before" onClick={() => { navigate("/account") }} /> :
                        <Button text="Login" variant="primary" Icon={SignInIcon} onClick={() => { navigate("/login") }} />
            }
        </>
    )
}

export function Header() {
    return (<>
        <div className="w-full h-18 px-24 border-2 flex justify-between items-center">
            <div>LOGO</div>
            <div className="flex justify-between">
                <Link className="px-5" to="/discover">Discover</Link>
                <Link className="px-5" to="/career">Career</Link>
                <Link className="px-5" to="/date">Date</Link>
            </div>
            <HeaderLoginAccountButton />
        </div>
    </>)
}