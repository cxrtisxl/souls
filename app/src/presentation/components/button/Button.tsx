import type React from "react";

export type ButtonProps = {
    text: string,
    Icon?: React.ComponentType<{ className?: string }>,
    iconPosition?: "before" | "after",
    variant: "primary" | "secondary",
    onClick: () => void,
}

const variantStyles = {
    primary: "border-black",
    secondary: "border-gray-700",
} as const;

export function Button({ text, Icon, variant, onClick, iconPosition = "after" }: ButtonProps) {
    return (
        <button
            onClick={onClick}
            className={`
                px-6 py-2
                rounded-full border-2
                bg-bg
                cursor-pointer ${variantStyles[variant]}
                flex justify-between items-center gap-4
            `}
        >

            {iconPosition == "before" ?
                <>
                    {Icon && <Icon className="w-[1.2em] h-[1.2em]" />}
                    <div>{text}</div>
                </>
                :
                <>
                    <div>{text}</div>
                    {Icon && <Icon className="w-[1.2em] h-[1.2em]" />}
                </>
            }

        </button>
    );
}