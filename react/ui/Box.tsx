import type { ComponentPropsWithoutRef } from "react";
import { tokenClasses } from "design-language";

type BoxProps = ComponentPropsWithoutRef<"section"> & {
	space: TokenValue<"space">;
};

export function Box({ space, className, ...props }: BoxProps) {
	const classes = [className, ...tokenClasses({ space })];
	return <section {...props} className={classes.filter(Boolean).join(" ")} />;
}
