// ThemeContext.tsx
import { createContext, useContext, useEffect, useRef, useState, type ReactNode } from "react";

type ColorTheme = "light" | "dark"
type Theme = ColorTheme | "system";
type ThemeContextValue = { theme: Theme; toggleTheme: () => void };

const ThemeContext = createContext<ThemeContextValue | null>(null);

export function ThemeProvider({ children }: { children: ReactNode }) {
    const [system, setSystem] = useState<ColorTheme>(
        () => window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light"
    );
    const [selected, setSelected] = useState<Theme>(
        () => (localStorage.getItem("theme") as Theme) ?? "system"
    );
    const resolvedTheme: ColorTheme = selected === "system" ? system : selected;

    useEffect(() => {
        const themeMediaQuery = window.matchMedia("(prefers-color-scheme: dark)");
        const handleChange = (ev: MediaQueryListEvent) => {
            setSystem(ev.matches ? "dark" : "light");
        }
        themeMediaQuery.addEventListener("change", handleChange)
        return () => themeMediaQuery.removeEventListener("change", handleChange);
    }, []);

    useEffect(() => {
        document.documentElement.classList.toggle("dark", resolvedTheme === "dark");
        if (selected === "system") {
            localStorage.removeItem("theme");
        } else {
            localStorage.setItem("theme", selected);
        }
    }, [selected, resolvedTheme]);

    const toggleSelectedTheme = () => {
        switch (selected) {
            case "system": { setSelected("light"); break; }
            case "light": { setSelected("dark"); break; }
            case "dark": { setSelected("system"); }
        }
    }

    return (
        <ThemeContext.Provider value={{ theme: selected, toggleTheme: toggleSelectedTheme }
        }>
            {children}
        </ThemeContext.Provider>
    );
}

export function useTheme() {
    const ctx = useContext(ThemeContext);
    if (!ctx) throw new Error("useTheme must be used within ThemeProvider");
    return ctx;
}