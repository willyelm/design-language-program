import styles from "./Slider.module.css";

type SliderProps = {
	label: string;
	min: number;
	max: number;
	value: number;
	onChange: (value: number) => void;
};

export function Slider({ label, min, max, value, onChange }: SliderProps) {
	return (
		<label className={styles.label}>
			{label}
			<input
				className={styles.input}
				type="range"
				aria-orientation="vertical"
				min={min}
				max={max}
				value={value}
				onChange={(event) => onChange(event.currentTarget.valueAsNumber)}
			/>
		</label>
	);
}
