import { Singleflight } from "@/helpers/singleflight";
import { create } from "zustand";

type State = {
    id: string,
    email: string,
    name: string,
    created: string,
}

type Actions = {
    get: () => void;
}

const fetchUser = new Singleflight(
    `${process.env.BUN_PUBLIC_API_URL}/user`,
    "GET",
    "include",
)

export const useUser = create<State & Actions>((set) => ({
    id: "",
    email: "",
    name: "",
    created: "",

    get: () => { }
}))