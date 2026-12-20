import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/i18n/i18n.dart';
import '../../core/providers.dart';
import '../../core/theme/lumen.dart';
import '../../core/widgets/lumen.dart';
import 'settings_widgets.dart';

/// Windows service / autostart / desktop shortcut controls (mirrors the web
/// settings page's Start section).
class StartupSettingsPage extends ConsumerStatefulWidget {
  const StartupSettingsPage({super.key});

  @override
  ConsumerState<StartupSettingsPage> createState() => _StartupState();
}

class _StartupState extends ConsumerState<StartupSettingsPage> {
  Map<String, dynamic>? _status;
  bool _loading = true;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final json = await ref
          .read(apiClientProvider)
          .get<Map<String, dynamic>>('api/install');
      if (!mounted) return;
      setState(() {
        _status = json;
        _loading = false;
      });
    } on Object catch (error) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = '$error';
      });
    }
  }

  Future<void> _run(I18n i18n, String action, {String? confirm}) async {
    if (_busy) return;
    if (confirm != null && confirm.isNotEmpty) {
      final ok = await showDialog<bool>(
        context: context,
        builder: (context) => AlertDialog(
          backgroundColor: LumenPalette.of(context).overlay,
          content: Text(confirm),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(context).pop(false),
              child: Text(i18n.t('common.cancel')),
            ),
            TextButton(
              onPressed: () => Navigator.of(context).pop(true),
              child: Text(i18n.t('common.confirm')),
            ),
          ],
        ),
      );
      if (ok != true) return;
    }
    if (!mounted) return;
    setState(() => _busy = true);
    try {
      final json = await ref
          .read(apiClientProvider)
          .post<Map<String, dynamic>>('api/install', body: {'action': action});
      final message = json['message'] as String? ?? '';
      final doc = json['status'];
      if (!mounted) return;
      setState(() {
        _busy = false;
        if (doc is Map) _status = Map<String, dynamic>.from(doc);
      });
      if (message.isNotEmpty) {
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text(message)));
      }
      await _load();
    } on Object catch (error) {
      if (!mounted) return;
      setState(() => _busy = false);
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text('$error')));
      await _load();
    }
  }

  String _serviceState(I18n i18n, String state) => switch (state) {
        'running' => i18n.t('settings.startupRunning'),
        'stopped' => i18n.t('settings.startupStopped'),
        'start-pending' => i18n.t('settings.startupStartPending'),
        'stop-pending' => i18n.t('settings.startupStopPending'),
        _ => state,
      };

  @override
  Widget build(BuildContext context) {
    final i18n = ref.watch(i18nProvider);
    if (_loading && _status == null) {
      return const Center(
        child: SizedBox(
          width: 22,
          height: 22,
          child: CircularProgressIndicator(strokeWidth: 2),
        ),
      );
    }
    if (_error != null && _status == null) {
      return Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(_error!, style: SettingsText.secondary(context)),
            const SizedBox(height: LumenSpace.md),
            LumenButton(
              label: i18n.t('common.retry'),
              variant: LumenButtonVariant.secondary,
              size: LumenButtonSize.medium,
              onPressed: _load,
            ),
          ],
        ),
      );
    }
    final st = _status ?? const <String, dynamic>{};
    final supported = st['supported'] == true;
    final asService = st['running_as_service'] == true;
    final autostart =
        (st['autostart'] as Map?)?.cast<String, dynamic>() ?? const {};
    final service =
        (st['service'] as Map?)?.cast<String, dynamic>() ?? const {};
    final shortcut =
        (st['shortcut'] as Map?)?.cast<String, dynamic>() ?? const {};
    final autoInstalled = autostart['installed'] == true;
    final autoHere = autostart['points_here'] == true;
    final svcInstalled = service['installed'] == true;
    final svcState = service['state'] as String? ?? '';
    final svcRunning = svcState == 'running';

    return SettingsScroll(
      children: [
        SettingsSection(
          title: i18n.t('settings.startupMode'),
          children: [
            SettingsRow(
              label: i18n.t('settings.startupCurrent'),
              helper: asService
                  ? i18n.t('settings.startupServiceMode')
                  : i18n.t('settings.startupProcessMode'),
            ),
            SettingsRow(
              label: i18n.t('settings.startupManaged'),
              helper: i18n.t('settings.startupManagedHint'),
            ),
          ],
        ),
        if (!supported)
          SettingsSection(
            title: i18n.t('settings.startupOptions'),
            children: [
              SettingsRow(
                label: i18n.t('settings.startupUnsupported'),
                labelColor: LumenPalette.of(context).textSecondary,
              ),
            ],
          )
        else ...[
          SettingsSection(
            title: i18n.t('settings.startupOptions'),
            children: [
              SettingsRow(
                label: i18n.t('settings.startupAutostart'),
                badge: !autoInstalled
                    ? i18n.t('settings.startupOff')
                    : autoHere
                        ? i18n.t('settings.startupOn')
                        : i18n.t('settings.startupOther'),
                helper: i18n.t('settings.startupAutostartDesc'),
                child: LumenButton(
                  label: autoInstalled
                      ? i18n.t('settings.startupDisable')
                      : i18n.t('settings.startupEnable'),
                  variant: autoInstalled
                      ? LumenButtonVariant.ghost
                      : LumenButtonVariant.secondary,
                  size: LumenButtonSize.compact,
                  loading: _busy,
                  onPressed: autoInstalled
                      ? (asService
                          ? null
                          : () => _run(
                                i18n,
                                'autostart-uninstall',
                                confirm: autoHere
                                    ? null
                                    : '${i18n.t('settings.startupAutostartOtherConfirm')}\n${autostart['command'] ?? ''}',
                              ))
                      : (asService || svcInstalled
                          ? null
                          : () => _run(i18n, 'autostart-install')),
                ),
              ),
              SettingsRow(
                label: i18n.t('settings.startupService'),
                badge: svcInstalled
                    ? _serviceState(i18n, svcState)
                    : i18n.t('settings.startupNotInstalled'),
                helper: i18n.t('settings.startupServiceDesc'),
                child: Wrap(
                  spacing: LumenSpace.xs,
                  children: [
                    if (!svcInstalled)
                      LumenButton(
                        label: i18n.t('settings.startupInstallStart'),
                        variant: LumenButtonVariant.secondary,
                        size: LumenButtonSize.compact,
                        loading: _busy,
                        onPressed: asService
                            ? null
                            : () => _run(
                                  i18n,
                                  'service-install',
                                  confirm:
                                      i18n.t('settings.startupServiceInstallConfirm'),
                                ),
                      )
                    else ...[
                      if (svcRunning)
                        LumenButton(
                          label: i18n.t('settings.startupStop'),
                          variant: LumenButtonVariant.ghost,
                          size: LumenButtonSize.compact,
                          loading: _busy,
                          onPressed: _busy
                              ? null
                              : () => _run(
                                    i18n,
                                    'service-stop',
                                    confirm:
                                        i18n.t('settings.startupServiceStopConfirm'),
                                  ),
                        )
                      else if (!asService)
                        LumenButton(
                          label: i18n.t('settings.startupStart'),
                          variant: LumenButtonVariant.secondary,
                          size: LumenButtonSize.compact,
                          loading: _busy,
                          onPressed: _busy
                              ? null
                              : () => _run(
                                    i18n,
                                    'service-start',
                                    confirm:
                                        i18n.t('settings.startupServiceStartConfirm'),
                                  ),
                        ),
                      LumenButton(
                        label: i18n.t('settings.startupUninstall'),
                        variant: LumenButtonVariant.ghost,
                        size: LumenButtonSize.compact,
                        loading: _busy,
                        onPressed: _busy
                            ? null
                            : () => _run(
                                  i18n,
                                  'service-uninstall',
                                  confirm:
                                      i18n.t('settings.startupServiceUninstallConfirm'),
                                ),
                      ),
                    ],
                  ],
                ),
              ),
              SettingsRow(
                label: i18n.t('settings.startupShortcut'),
                badge: shortcut['exists'] == true
                    ? i18n.t('settings.startupShortcutExists')
                    : i18n.t('settings.startupShortcutMissing'),
                helper: i18n.t('settings.startupShortcutDesc'),
                child: LumenButton(
                  label: shortcut['exists'] == true
                      ? i18n.t('settings.startupRemove')
                      : i18n.t('settings.startupCreate'),
                  variant: shortcut['exists'] == true
                      ? LumenButtonVariant.ghost
                      : LumenButtonVariant.secondary,
                  size: LumenButtonSize.compact,
                  loading: _busy,
                  onPressed: _busy
                      ? null
                      : () => _run(
                            i18n,
                            shortcut['exists'] == true
                                ? 'shortcut-remove'
                                : 'shortcut-create',
                          ),
                ),
              ),
            ],
          ),
        ],
      ],
    );
  }
}
