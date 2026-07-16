import { useTheme } from "@/theme";

export function ThemeToggle() {
    const { theme, toggleTheme } = useTheme();
    return (
        <button onClick={toggleTheme}>
            {theme === "dark" ? "🌙" : theme === "system" ? "💻" : "☀️"}
        </button>
    );
}