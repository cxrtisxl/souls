import type React from "react";

export type ButtonPlaceholderProps = {
    width?: number
}

export function ButtonPlaceholder({ width = 100 }: ButtonPlaceholderProps) {

    return (
        <div
            style={{ minWidth: `${width}px`, boxSizing: "content-box", minHeight: "1lh" }}
            className={`
                px-6 py-2
                rounded-full
                bg-bg-placeholder
                flex justify-between items-center gap-4
            `}
        ></div>
    );
}