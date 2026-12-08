import type { ComponentPropsWithoutRef } from "react";
import styles from "./Button.module.css";

type ButtonProps = ComponentPropsWithoutRef<"button"> & {
	variant: "accent" | "icon";
};

export function Button({ variant, className, type = "button", ...props }: ButtonProps) {
	const classes = [styles.button, styles[variant], className].filter(Boolean).join(" ");
	return <button {...props} type={type} className={classes} />;
}
