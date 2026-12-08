import styles from "./Switch.module.css";

type SwitchProps = {
	label: string;
	checked: boolean;
	onChange: (checked: boolean) => void;
};

export function Switch({ label, checked, onChange }: SwitchProps) {
	return (
		<label className={styles.label}>
			<input
				className={styles.track}
				type="checkbox"
				role="switch"
				checked={checked}
				onChange={(event) => onChange(event.currentTarget.checked)}
			/>
			{label}
		</label>
	);
}
