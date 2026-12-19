import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/models/status.dart';
import '../../core/providers.dart';
import '../../core/widgets/lumen.dart';
import 'settings_draft.dart';
import 'settings_tab.dart';
import 'settings_widgets.dart';

class UpdateSettingsPage extends SettingsTab {
  const UpdateSettingsPage({super.key});

  @override
  ConsumerState<UpdateSettingsPage> createState() => _UpdateState();
}

class _UpdateState extends SettingsTabState<UpdateSettingsPage> {
  @override
  List<String> get sectionNames => const ['update'];

  bool _checking = false;

  Future<void> _post(String path) async {
    setState(() => _checking = true);
    try {
      await ref.read(apiClientProvider).post<void>(path);
    } on Object catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text('$error')));
    } finally {
      if (mounted) setState(() => _checking = false);
    }
  }

  @override
  List<Widget> buildFields(BuildContext context, SettingsDraft draft) {
    final i18n = ref.watch(i18nProvider);
    final status = ref.watch(statusProvider);
    final rawUpdate = status?.raw['update'];
    final update =
        rawUpdate is Map<String, dynamic> ? rawUpdate : const <String, dynamic>{};
    final updateError = status?.raw['update_error'] as String?;
    final installable = update['installable'] == true;

    Widget info(String label, String value, {Color? color}) => SettingsRow(
          label: label,
          child: Text(
            value,
            style: SettingsText.body(context).copyWith(color: color),
          ),
        );

    return [
      if (updateError != null && updateError.isNotEmpty)
        SettingsNotice(text: updateError, error: true),
      SettingsSection(
        title: i18n.t('settings.update'),
        children: [
          SettingsToggle(
            label: i18n.t('settings.updateEnabled'),
            value: draft.get('update', 'enabled', true),
            onChanged: (v) =>
                setState(() => draft.set('update', 'enabled', v)),
          ),
          SettingsToggle(
            label: i18n.t('settings.autoInstall'),
            value: draft.get('update', 'auto_install', false),
            onChanged: (v) =>
                setState(() => draft.set('update', 'auto_install', v)),
          ),
          SettingsToggle(
            label: i18n.t('settings.prerelease'),
            value: draft.get('update', 'prerelease', false),
            onChanged: (v) =>
                setState(() => draft.set('update', 'prerelease', v)),
          ),
          SettingsField(
            label: i18n.t('settings.intervalHours'),
            child: SettingsTextField(
              value: '${draft.getInt('update', 'interval_hours', 24)}',
              onChanged: (v) => setState(
                () => draft.set(
                  'update',
                  'interval_hours',
                  int.tryParse(v.trim()) ?? 0,
                ),
              ),
            ),
          ),
          SettingsField(
            label: i18n.t('settings.repo'),
            helper: 'owner/name',
            child: SettingsTextField(
              value: draft.get('update', 'repo', ''),
              onChanged: (v) =>
                  setState(() => draft.set('update', 'repo', v)),
            ),
          ),
          SettingsField(
            label: i18n.t('settings.apiBase'),
            child: SettingsTextField(
              value: draft.get('update', 'api_base', ''),
              onChanged: (v) =>
                  setState(() => draft.set('update', 'api_base', v)),
            ),
          ),
          SettingsField(
            label: i18n.t('settings.mirror'),
            child: SettingsTextField(
              value: draft.get('update', 'mirror', ''),
              hint: 'https://ghfast.top/',
              onChanged: (v) =>
                  setState(() => draft.set('update', 'mirror', v)),
            ),
          ),
        ],
      ),
      SettingsSection(
        title: i18n.t('settings.checkUpdate'),
        children: [
          if (status != null)
            info(i18n.t('status.version'), status.displayVersion),
          if (update['latest'] != null)
            info(i18n.t('settings.latest'), shortVersion('${update['latest']}')),
          if (update['installable'] != null)
            info(
              i18n.t('settings.installable'),
              update['installable'] == true
                  ? i18n.t('option.yes')
                  : i18n.t('option.no'),
            ),
          if (update['reason'] != null && '${update['reason']}'.isNotEmpty)
            info(i18n.t('settings.updateReason'), '${update['reason']}'),
          SettingsActions(
            children: [
              LumenButton(
                label: i18n.t('settings.checkUpdate'),
                variant: LumenButtonVariant.secondary,
                size: LumenButtonSize.medium,
                icon: Icons.refresh,
                loading: _checking,
                onPressed: _checking ? null : () => _post('api/update/check'),
              ),
              LumenButton(
                label: i18n.t('settings.installUpdate'),
                size: LumenButtonSize.medium,
                icon: Icons.system_update_alt,
                onPressed: installable ? () => _post('api/update/install') : null,
              ),
            ],
          ),
        ],
      ),
    ];
  }
}
