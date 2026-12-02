#include "theme.hpp"

#include <QColor>
#include <QFontDatabase>
#include <QGuiApplication>
#include <QStyleHints>
#include <QQmlApplicationEngine>
#include <QQuickStyle>
#include <QVariant>

#if QT_VERSION >= QT_VERSION_CHECK(6, 12, 0)
#include <QAccessibilityHints>
#endif

#include <algorithm>
#include <cmath>

class ThemeSource : public QObject {
    Q_OBJECT

public:
    Q_INVOKABLE QVariantMap colors(bool dark, double hue, double lightness) const {
        QVariantMap result;
        for (const auto& token : dark ? theme::dark : theme::light) {
            const auto& value = token.value;
            QColor color(value.r, value.g, value.b, value.a);
            if (value.dynamic) {
                const double turn = std::fmod(std::fmod(hue + value.hue, 360) + 360, 360) / 360;
                const double light = value.usesLightness ? lightness * value.factor / 100 : value.lightness;
                color = QColor::fromHslF(turn, std::clamp(value.saturation, 0.0, 1.0),
                                        std::clamp(light, 0.0, 1.0), value.a / 255.0);
            }
            result.insert(QString::fromLatin1(token.name), color);
        }
        return result;
    }

    Q_INVOKABLE QVariantMap metrics(bool compact) const {
        QVariantMap result;
        for (const auto& token : compact ? theme::compact : theme::regular) {
            result.insert(QString::fromLatin1(token.name), token.value);
        }
        return result;
    }
};

int main(int argc, char* argv[]) {
    QGuiApplication app(argc, argv);
    app.setFont(QFontDatabase::systemFont(QFontDatabase::GeneralFont));
    QQuickStyle::setStyle(QStringLiteral("Basic"));

    ThemeSource themeSource;
    QQmlApplicationEngine engine;
    bool reducedMotion = false;
#if QT_VERSION >= QT_VERSION_CHECK(6, 12, 0)
    reducedMotion = app.styleHints()->accessibility()->motionPreference() == Qt::MotionPreference::ReducedMotion;
#endif
    engine.setInitialProperties({
        {"themeSource", QVariant::fromValue(&themeSource)},
        {"reducedMotion", reducedMotion},
    });
    engine.loadFromModule("Design.Preview", "Main");
    if (engine.rootObjects().isEmpty()) return 1;
    return app.exec();
}

#include "main.moc"
