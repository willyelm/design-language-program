import { type CSSProperties, useState } from "react";
import styles from "./App.module.css";
import { Box } from "./ui/Box";
import { Button } from "./ui/Button";
import { Slider } from "./ui/Slider";
import { Switch } from "./ui/Switch";

export function App() {
	const [scheme, setScheme] = useState<SchemeToken>("light");
	const [density, setDensity] = useState<DensityToken>("regular");
	const [playing, setPlaying] = useState(false);
	const [accent, setAccent] = useState(248);
	const [light, setLight] = useState(55);
	const [typeSize, setTypeSize] = useState(44);
	const themeStyle: CSSProperties & { "--accent": number; "--light": string } =
		{
			"--accent": accent,
			"--light": `${light}%`,
		};

	return (
		<main
			className={styles.app}
			data-scheme={scheme}
			data-density={density}
			style={themeStyle}
		>
			<Box className={styles.panel} space={{ default: "md", large: "xl" }} aria-label="Programmable Design Language">
				<div className={styles.controls}>
					<Button
						variant="accent"
						className={styles.play}
						onClick={() => setPlaying(!playing)}
					>
						{playing ? "Pause" : "Play"}
					</Button>
					<div className={styles.switches}>
						<Switch
							label="Dark"
							checked={scheme === "dark"}
							onChange={(checked) => setScheme(checked ? "dark" : "light")}
						/>
						<Switch
							label="Compact"
							checked={density === "compact"}
							onChange={(checked) => setDensity(checked ? "compact" : "regular")}
						/>
					</div>
					<Button
						variant="icon"
						className={styles.next}
						aria-label="Cycle accent color"
						onClick={() => setAccent((accent + 55) % 360)}
					>
						<svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
							<path
								d="m9 6 6 6-6 6"
								stroke="currentColor"
								strokeLinecap="round"
								strokeLinejoin="round"
							/>
						</svg>
					</Button>
					<div className={styles.sliders}>
						<Slider label="Hue" min={0} max={359} value={accent} onChange={setAccent} />
						<Slider label="Light" min={30} max={74} value={light} onChange={setLight} />
						<Slider label="Type" min={30} max={58} value={typeSize} onChange={setTypeSize} />
					</div>
					<div className={styles.lines} aria-hidden="true">
						<i />
						<i />
						<i />
					</div>
					<div
						className={styles.sample}
						aria-hidden="true"
						style={{ fontSize: typeSize }}
					>
						A
					</div>
				</div>
			</Box>
			<div className={playing ? `${styles.orb} ${styles.moving}` : styles.orb} aria-hidden="true" />
		</main>
	);
}
