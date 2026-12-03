import { type CSSProperties, useState } from "react";
import styles from "./App.module.css";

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
			data-theme="glass"
			data-scheme={scheme}
			data-density={density}
			style={themeStyle}
		>
			<section className={`${styles.panel} ${styles.m_panel}`} aria-label="Programmable Design Language">
				<div className={styles.controls}>
					<button
						type="button"
						className={styles.action}
						onClick={() => setPlaying(!playing)}
					>
						{playing ? "Pause" : "Play"}
					</button>
					<div className={styles.switches}>
						<label>
							<input
								type="checkbox"
								role="switch"
								checked={scheme === "dark"}
								onChange={(event) => setScheme(event.target.checked ? "dark" : "light")}
							/>{" "}
							Dark
						</label>
						<label>
							<input
								type="checkbox"
								role="switch"
								checked={density === "compact"}
								onChange={(event) => setDensity(event.target.checked ? "compact" : "regular")}
							/>{" "}
							Compact
						</label>
					</div>
					<button
						type="button"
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
					</button>
					<div className={styles.sliders}>
						<label>
							Hue
							<input
								type="range"
								aria-orientation="vertical"
								min="0"
								max="359"
								value={accent}
								onChange={(event) => setAccent(Number(event.target.value))}
							/>
						</label>
						<label>
							Light
							<input
								type="range"
								aria-orientation="vertical"
								min="30"
								max="74"
								value={light}
								onChange={(event) => setLight(Number(event.target.value))}
							/>
						</label>
						<label>
							Type
							<input
								type="range"
								aria-orientation="vertical"
								min="30"
								max="58"
								value={typeSize}
								onChange={(event) => setTypeSize(Number(event.target.value))}
							/>
						</label>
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
			</section>
			<div className={playing ? `${styles.orb} ${styles.moving}` : styles.orb} aria-hidden="true" />
		</main>
	);
}
