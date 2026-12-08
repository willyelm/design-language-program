import QtQuick
import QtQuick.Controls
import QtQuick.Effects
import QtQuick.Shapes

ApplicationWindow {
    id: preview

    required property var themeSource
    required property bool reducedMotion
    readonly property real fastDuration: reducedMotion ? 0 : metrics.fast
    readonly property var colors: themeSource.colors(dark.checked, hue.slider.value, light.slider.value)
    readonly property var metrics: themeSource.metrics(compact.checked)
    readonly property bool narrow: width <= 420
    readonly property real pageInset: metrics.pageInset / (narrow ? 2 : 1)
    readonly property real panelInset: narrow ? Math.min(metrics.padding, width * metrics.fluidGap * 2) : metrics.padding
    readonly property real gap: narrow ? Math.min(metrics.gap, width * metrics.fluidGap) : metrics.gap
    property bool playing: false
    property real drift: 0

    width: 840
    height: 460
    minimumWidth: 320
    minimumHeight: 300
    visible: true
    title: "Programmable Design Language"

    font.weight: metrics.weight

    component Glow: Shape {
        id: glow
        required property color tint
        required property real centerX
        required property real centerY
        required property real reach
        property bool round: false

        ShapePath {
            strokeWidth: -1
            fillGradient: RadialGradient {
                centerX: glow.width * glow.centerX
                centerY: glow.height * glow.centerY
                focalX: centerX
                focalY: centerY
                centerRadius: Math.max(glow.width, glow.height) * glow.reach
                GradientStop { position: 0; color: glow.tint }
                GradientStop { position: 1; color: "transparent" }
            }
            PathLine { x: glow.round ? glow.width / 2 : glow.width; y: 0 }
            PathLine { x: glow.round ? glow.width / 2 : glow.width; y: glow.round ? 0 : glow.height }
            PathLine { x: 0; y: glow.round ? 0 : glow.height }
            PathLine { x: 0; y: 0 }
            PathAngleArc {
                centerX: glow.width / 2
                centerY: glow.height / 2
                radiusX: glow.round ? glow.width / 2 : 0
                radiusY: glow.round ? glow.height / 2 : 0
                startAngle: 0
                sweepAngle: 360
                moveToStart: true
            }
        }
    }

    component GlassSurface: Rectangle {
        id: surface
        property bool focusEdge: false

        Rectangle {
            anchors.fill: parent
            radius: surface.radius
            color: "transparent"
            border.width: surface.focusEdge ? preview.metrics.strong : preview.metrics.thin
            border.color: surface.focusEdge ? preview.colors.text : preview.colors.highlight
            z: 1
        }
    }

    component GlassButton: Button {
        id: glass
        property bool prominent: false
        hoverEnabled: true
        palette.buttonText: preview.colors.text
        background: GlassSurface {
            radius: height / 2
            focusEdge: glass.visualFocus
            color: glass.prominent
                ? (glass.hovered ? preview.colors.accentTintHover : preview.colors.accentTint)
                : (glass.hovered ? preview.colors.controlHover : preview.colors.control)
            Behavior on color { ColorAnimation { duration: preview.fastDuration } }
        }
    }

    component GlassSwitch: Switch {
        id: toggle
        padding: 0
        spacing: preview.metrics.smallGap
        font.pixelSize: preview.metrics.caption
        contentItem: Text {
            text: toggle.text
            font: toggle.font
            color: preview.colors.text
            leftPadding: toggle.indicator.width + toggle.spacing
            verticalAlignment: Text.AlignVCenter
        }
        indicator: GlassSurface {
            width: 2 * preview.metrics.smallSize
            height: preview.metrics.smallSize
            y: (toggle.height - height) / 2
            radius: height / 2
            color: toggle.checked ? preview.colors.accent : preview.colors.recessed
            focusEdge: toggle.visualFocus
            Behavior on color { ColorAnimation { duration: preview.fastDuration } }

            Rectangle {
                width: parent.height
                height: width
                radius: width / 2
                x: toggle.checked ? width : 0
                color: preview.colors.onAccent
                Behavior on x { NumberAnimation { duration: preview.fastDuration; easing.type: Easing.OutQuad } }
            }
        }
    }

    component RangeControl: Column {
        id: range
        required property string label
        property alias slider: input
        spacing: preview.metrics.smallGap

        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            text: range.label
            color: preview.colors.text
            font.pixelSize: preview.metrics.caption
            font.weight: preview.metrics.weight
        }
        Slider {
            id: input
            Accessible.name: range.label
            anchors.horizontalCenter: parent.horizontalCenter
            orientation: Qt.Vertical
            stepSize: 1
            snapMode: Slider.SnapAlways
            width: preview.metrics.smallSize
            height: preview.metrics.mediumSize + preview.metrics.largeSize
            padding: 0

            background: Rectangle {
                x: (input.width - width) / 2
                y: input.handle.height / 2
                width: preview.metrics.unit
                height: input.height - input.handle.height
                radius: width / 2
                color: preview.colors.recessed
                Rectangle {
                    y: input.visualPosition * parent.height
                    width: parent.width
                    height: parent.height - y
                    radius: width / 2
                    color: preview.colors.accent
                }
            }
            handle: Rectangle {
                width: preview.metrics.smallSize * 0.7
                height: width
                x: (input.width - width) / 2
                y: input.visualPosition * (input.height - height)
                radius: width / 2
                color: preview.colors.accent
                border.width: input.visualFocus ? preview.metrics.strong : preview.metrics.thin
                border.color: input.visualFocus ? preview.colors.text : preview.colors.highlight
            }
        }
    }

    SequentialAnimation on drift {
        running: preview.playing && !preview.reducedMotion
        loops: Animation.Infinite
        NumberAnimation { from: 0; to: 1; duration: preview.metrics.slow; easing.type: Easing.InOutQuad }
        NumberAnimation { from: 1; to: 0; duration: preview.metrics.slow; easing.type: Easing.InOutQuad }
    }

    Item {
        id: backdrop
        anchors.fill: parent
        clip: true

        Rectangle {
            anchors.fill: parent
            color: preview.colors.canvas
            Behavior on color { ColorAnimation { duration: preview.fastDuration } }
        }
        Glow { anchors.fill: parent; centerX: 0.2; centerY: 0.83; reach: 0.52; tint: preview.colors.canvasLower }
        Glow { anchors.fill: parent; centerX: 0.8; centerY: 0.18; reach: 0.48; tint: preview.colors.canvasUpper }

        Rectangle {
            readonly property real travel: preview.playing && !preview.reducedMotion ? preview.drift : 0
            x: backdrop.width * 0.41 - width * 0.35 * travel
            y: backdrop.height * 0.3 - height * 0.2 * travel
            width: Math.min(backdrop.width * preview.metrics.fluidSize, preview.metrics.maxWidth)
            height: width
            scale: 1 - 0.16 * travel
            radius: width / 2
            color: preview.colors.orb

            Glow { anchors.fill: parent; round: true; centerX: 0.75; centerY: 0.9; reach: 0.68; tint: preview.colors.orbShade }
            Glow { anchors.fill: parent; round: true; centerX: 0.28; centerY: 0.2; reach: 0.52; tint: preview.colors.orbHighlight }
        }
    }

    Item {
        id: panel
        anchors.centerIn: parent
        width: Math.min(preview.width - 2 * preview.pageInset, preview.metrics.maxWidth)
        height: controls.height + 2 * preview.panelInset

        Rectangle {
            id: panelMask
            anchors.fill: parent
            radius: preview.metrics.panelRadius
            color: "white"
            visible: false
            layer.enabled: true
        }
        ShaderEffectSource {
            id: backgroundSample
            anchors.fill: parent
            sourceItem: backdrop
            sourceRect: Qt.rect(panel.x, panel.y, width, height)
            visible: false
        }
        MultiEffect {
            anchors.fill: parent
            source: backgroundSample
            maskEnabled: true
            maskSource: panelMask
            blurEnabled: true
            blur: 1
            blurMax: Math.round(preview.metrics.blur)
            saturation: preview.metrics.saturation - 1
            autoPaddingEnabled: false
        }
        GlassSurface {
            anchors.fill: parent
            radius: preview.metrics.panelRadius
            color: preview.colors.panel
            Behavior on color { ColorAnimation { duration: preview.fastDuration } }
        }

        Item {
            id: controls
            readonly property real endWidth: sample.width
            readonly property real leftWidth: (width - endWidth - 2 * preview.gap) * 1.4 / 2.4
            readonly property real middleWidth: width - leftWidth - endWidth - 2 * preview.gap
            readonly property real secondRow: preview.metrics.mediumSize + preview.gap
            x: preview.panelInset
            y: preview.panelInset
            width: panel.width - 2 * x
            height: secondRow + Math.max(sliders.height, sample.height)

            GlassButton {
                objectName: "play"
                x: controls.leftWidth * 0.05
                y: preview.metrics.unit / 2
                width: controls.leftWidth * 0.9
                height: preview.metrics.mediumSize - preview.metrics.unit
                prominent: true
                text: preview.playing ? "Pause" : "Play"
                onClicked: preview.playing = !preview.playing
            }
            Column {
                x: controls.leftWidth + preview.gap
                y: (preview.metrics.mediumSize - height) / 2
                spacing: preview.metrics.smallGap

                GlassSwitch { id: dark; objectName: "dark"; text: "Dark" }
                GlassSwitch { id: compact; objectName: "compact"; text: "Compact" }
            }
            GlassButton {
                objectName: "next"
                Accessible.name: "Cycle accent color"
                anchors.right: parent.right
                width: preview.metrics.mediumSize
                height: width
                onClicked: hue.slider.value = (hue.slider.value + 55) % 360

                contentItem: Item {
                    Shape {
                        id: chevron
                        anchors.centerIn: parent
                        width: preview.metrics.smallSize
                        height: width

                        ShapePath {
                            strokeColor: preview.colors.text
                            strokeWidth: preview.metrics.strong
                            fillColor: "transparent"
                            capStyle: ShapePath.RoundCap
                            joinStyle: ShapePath.RoundJoin
                            startX: chevron.width * 0.375
                            startY: chevron.height * 0.25
                            PathLine { x: chevron.width * 0.625; y: chevron.height * 0.5 }
                            PathLine { x: chevron.width * 0.375; y: chevron.height * 0.75 }
                        }
                    }
                }
            }

            Row {
                id: sliders
                width: controls.leftWidth
                y: controls.secondRow
                spacing: preview.metrics.smallGap
                readonly property real columnWidth: (width - 2 * spacing) / 3

                RangeControl {
                    id: hue
                    width: sliders.columnWidth
                    label: "Hue"
                    slider.objectName: "hue"
                    slider.from: 0
                    slider.to: 359
                    slider.value: 248
                }
                RangeControl {
                    id: light
                    width: sliders.columnWidth
                    label: "Light"
                    slider.objectName: "light"
                    slider.from: 30
                    slider.to: 74
                    slider.value: 55
                }
                RangeControl {
                    id: typeSize
                    width: sliders.columnWidth
                    label: "Type"
                    slider.objectName: "typeSize"
                    slider.from: 30
                    slider.to: 58
                    slider.value: 44
                }
            }
            Column {
                x: controls.leftWidth + preview.gap
                y: controls.secondRow + (sliders.height - height) / 2
                width: controls.middleWidth * 0.75
                spacing: preview.metrics.smallGap

                Repeater {
                    model: [1, 0.7, 0.85]
                    Rectangle {
                        required property real modelData
                        width: parent.width * modelData
                        height: preview.metrics.unit
                        radius: height / 2
                        color: preview.colors.muted
                    }
                }
            }
            GlassSurface {
                id: sample
                anchors.right: parent.right
                y: controls.secondRow + (sliders.height - height) / 2
                width: preview.narrow ? preview.metrics.mediumSize : preview.metrics.largeSize
                height: preview.metrics.largeSize
                radius: preview.metrics.radius
                color: preview.colors.control
                Text {
                    anchors.centerIn: parent
                    objectName: "typeSample"
                    text: "A"
                    color: preview.colors.text
                    font.pixelSize: typeSize.slider.value
                    Behavior on font.pixelSize { NumberAnimation { duration: preview.fastDuration } }
                }
            }
        }
    }
}
