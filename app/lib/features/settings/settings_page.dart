import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../core/providers.dart';
import '../../core/theme/lumen.dart';
import '../../core/widgets/lumen.dart';
import 'about_page.dart';
import 'agent_page.dart';
import 'general_page.dart';
import 'library_page.dart';
import 'nav_page.dart';
import 'playback_page.dart';
import 'scrape_page.dart';
import 'server_page.dart';
import 'sources_page.dart';
import 'startup_page.dart';
import 'settings_widgets.dart';
import 'trakt_page.dart';
import 'update_page.dart';

/// One settings category: its path segment, the card that opens it and the
/// page behind the card.
class SettingsCategory {
  const SettingsCategory({
    required this.id,
    required this.icon,
    required this.labelKey,
    required this.descriptionKey,
    required this.builder,
  });

  final String id;
  final IconData icon;
  final String labelKey;
  final String descriptionKey;
  final Widget Function({Key? key}) builder;
}

/// Settings: `/settings` lists the categories as cards, `/settings/<id>` is
/// one category. The category is a path segment, which fixes L32 (the tab
/// used to live outside the address).
class SettingsPage extends ConsumerWidget {
  const SettingsPage({super.key, this.tab});

  final String? tab;

  static const categories = <SettingsCategory>[
    SettingsCategory(
      id: 'general',
      icon: Icons.tune,
      labelKey: 'settings.general',
      descriptionKey: 'settings.generalDesc',
      builder: GeneralSettingsPage.new,
    ),
    SettingsCategory(
      id: 'nav',
      icon: Icons.space_dashboard_outlined,
      labelKey: 'settings.navCategory',
      descriptionKey: 'settings.navDesc',
      builder: NavSettingsPage.new,
    ),
    SettingsCategory(
      id: 'playback',
      icon: Icons.play_circle_outline,
      labelKey: 'settings.playback',
      descriptionKey: 'settings.playbackDesc',
      builder: PlaybackSettingsPage.new,
    ),
    SettingsCategory(
      id: 'sources',
      icon: Icons.storage_outlined,
      labelKey: 'settings.sources',
      descriptionKey: 'settings.sourcesDesc',
      builder: SourcesSettingsPage.new,
    ),
    SettingsCategory(
      id: 'emby',
      icon: Icons.dns_outlined,
      labelKey: 'settings.server',
      descriptionKey: 'settings.serverDesc',
      builder: ServerSettingsPage.new,
    ),
    SettingsCategory(
      id: 'scrape',
      icon: Icons.travel_explore,
      labelKey: 'settings.scrape',
      descriptionKey: 'settings.scrapeDesc',
      builder: ScrapeSettingsPage.new,
    ),
    SettingsCategory(
      id: 'trakt',
      icon: Icons.sync_alt,
      labelKey: 'settings.trakt',
      descriptionKey: 'settings.traktDesc',
      builder: TraktSettingsPage.new,
    ),
    SettingsCategory(
      id: 'library',
      icon: Icons.video_library_outlined,
      labelKey: 'settings.library',
      descriptionKey: 'settings.libraryDesc',
      builder: LibrarySettingsPage.new,
    ),
    SettingsCategory(
      id: 'startup',
      icon: Icons.power_settings_new,
      labelKey: 'settings.startup',
      descriptionKey: 'settings.startupDesc',
      builder: StartupSettingsPage.new,
    ),
    SettingsCategory(
      id: 'update',
      icon: Icons.system_update_alt,
      labelKey: 'settings.update',
      descriptionKey: 'settings.updateDesc',
      builder: UpdateSettingsPage.new,
    ),
    SettingsCategory(
      id: 'agent',
      icon: Icons.smart_toy_outlined,
      labelKey: 'settings.agent',
      descriptionKey: 'settings.agentDesc',
      builder: AgentSettingsPage.new,
    ),
    SettingsCategory(
      id: 'about',
      icon: Icons.info_outline,
      labelKey: 'settings.about',
      descriptionKey: 'settings.aboutDesc',
      builder: AboutSettingsPage.new,
    ),
  ];

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final i18n = ref.watch(i18nProvider);
    final mica = ref.watch(micaEnabledProvider);
    final root = i18n.t('nav.settings');

    // An unknown segment falls back to the cards rather than an empty page.
    SettingsCategory? current;
    for (final category in categories) {
      if (category.id == tab) current = category;
    }

    if (current == null) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _Header(children: [_HeaderTitle(root)]),
          Expanded(
            child: SettingsScroll(
              children: [
                for (final category in categories)
                  Padding(
                    padding: const EdgeInsets.only(bottom: LumenSpace.sm),
                    child: _CategoryCard(
                      icon: category.icon,
                      title: i18n.t(category.labelKey),
                      description: i18n.t(category.descriptionKey),
                      mica: mica,
                      onTap: () => context.go('/settings/${category.id}'),
                    ),
                  ),
              ],
            ),
          ),
        ],
      );
    }

    void back() => context.go('/settings');
    final p = LumenPalette.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _Header(
          children: [
            // The button's hit area is 44 but its glyph is 20: pull it left
            // so the arrow, not the invisible circle, lines up with the cards.
            Transform.translate(
              offset: const Offset(
                -(LumenSizes.iconButton - _backGlyph) / 2,
                0,
              ),
              child: LumenIconButton(
                icon: Icons.arrow_back,
                tooltip: i18n.t('common.back'),
                onTap: back,
              ),
            ),
            GestureDetector(
              onTap: back,
              child: _HeaderTitle(root, color: p.textSecondary),
            ),
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: LumenSpace.sm),
              child: Icon(
                Icons.chevron_right_rounded,
                size: 20,
                color: p.textTertiary,
              ),
            ),
            Flexible(child: _HeaderTitle(i18n.t(current.labelKey))),
          ],
        ),
        Expanded(child: current.builder()),
      ],
    );
  }

  static const _backGlyph = 20.0;
}

/// The title row. Both views give it the icon button's height, so the title
/// stays put when a card opens its page.
class _Header extends StatelessWidget {
  const _Header({required this.children});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    return SettingsColumn(
      child: Padding(
        padding: const EdgeInsets.only(
          top: LumenSpace.lg,
          bottom: LumenSpace.md,
        ),
        child: SizedBox(
          height: LumenSizes.iconButton,
          child: Row(children: children),
        ),
      ),
    );
  }
}

class _HeaderTitle extends StatelessWidget {
  const _HeaderTitle(this.text, {this.color});

  final String text;
  final Color? color;

  @override
  Widget build(BuildContext context) {
    return Text(
      text,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      style: LumenType.title.copyWith(
        color: color ?? LumenPalette.of(context).textPrimary,
      ),
    );
  }
}

/// A category on the settings home: icon tile, title, one line of what is
/// inside, and a chevron. The whole card is the target.
class _CategoryCard extends StatefulWidget {
  const _CategoryCard({
    required this.icon,
    required this.title,
    required this.description,
    required this.mica,
    required this.onTap,
  });

  final IconData icon;
  final String title;
  final String description;

  /// Whether the card sits over the window's Mica material.
  final bool mica;
  final VoidCallback onTap;

  @override
  State<_CategoryCard> createState() => _CategoryCardState();
}

class _CategoryCardState extends State<_CategoryCard> {
  bool _hover = false;
  bool _focused = false;

  @override
  Widget build(BuildContext context) {
    final p = LumenPalette.of(context);
    final brightness = Theme.of(context).brightness;
    return FocusableActionDetector(
      mouseCursor: SystemMouseCursors.click,
      onShowHoverHighlight: (v) => setState(() => _hover = v),
      onShowFocusHighlight: (v) => setState(() => _focused = v),
      actions: {
        ActivateIntent: CallbackAction<ActivateIntent>(
          onInvoke: (_) => widget.onTap(),
        ),
      },
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: widget.onTap,
        child: AnimatedContainer(
          duration: LumenMotion.fast,
          curve: LumenMotion.standard,
          height: 72,
          padding: const EdgeInsets.symmetric(horizontal: LumenSpace.lg),
          decoration: BoxDecoration(
            // Hover lifts the card one step. Over Mica both steps are a faint
            // wash instead of a solid surface, so the material shows through.
            color: widget.mica
                ? (_hover
                      ? LumenMaterial.micaCardFillHover(brightness)
                      : LumenMaterial.micaCardFill(brightness))
                : (_hover ? p.raised : p.surface),
            borderRadius: LumenRadius.rMd,
            border: Border.all(
              color: _focused
                  ? p.accent
                  : widget.mica
                  ? LumenMaterial.micaCardBorder(brightness)
                  : (_hover ? p.hairlineStrong : p.hairline),
            ),
          ),
          child: Row(
            children: [
              AnimatedContainer(
                duration: LumenMotion.fast,
                curve: LumenMotion.standard,
                width: 40,
                height: 40,
                decoration: BoxDecoration(
                  color: widget.mica
                      ? (_hover
                            ? LumenMaterial.micaCardFillHover(brightness)
                            : LumenMaterial.micaCardFill(brightness))
                      : (_hover ? p.overlay : p.raised),
                  borderRadius: LumenRadius.rSm,
                ),
                child: Icon(widget.icon, size: 20, color: p.textSecondary),
              ),
              const SizedBox(width: LumenSpace.lg),
              Expanded(
                child: Column(
                  mainAxisAlignment: MainAxisAlignment.center,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      widget.title,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: LumenType.body.copyWith(
                        color: p.textPrimary,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    const SizedBox(height: LumenSpace.xxs),
                    Text(
                      widget.description,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: LumenType.label.copyWith(
                        color: p.textSecondary,
                        fontWeight: FontWeight.w400,
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: LumenSpace.md),
              Icon(
                Icons.chevron_right_rounded,
                size: 20,
                color: _hover ? p.textSecondary : p.textTertiary,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
