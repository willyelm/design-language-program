declare module "*.module.css" {
	const classes: Readonly<Record<string, string>>;
	export default classes;
}

declare module "design-language" {
	const classes: Readonly<Record<string, string>>;
	export const tokenClasses: typeof import("../dist/design").tokenClasses;
	export default classes;
}
