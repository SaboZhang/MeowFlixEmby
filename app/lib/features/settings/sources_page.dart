import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:file_selector/file_selector.dart';
import 'package:flutter/services.dart';
import 'package:url_launcher/url_launcher.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/i18n/i18n.dart';
import '../../core/models/api_error.dart';
import '../../core/models/media_source.dart';
import '../../core/providers.dart';
import '../../core/theme/lumen.dart';
import '../../core/widgets/lumen.dart';
import 'settings_widgets.dart';

/// Settings → Media sources: list configured sources, add/edit/test/delete and
/// browse a saved source to pick its media root (M1).
class SourcesSettingsPage extends ConsumerStatefulWidget {
  const SourcesSettingsPage({super.key});

  @override
  ConsumerState<SourcesSettingsPage> createState() => _SourcesState();
}

class _SourcesState extends ConsumerState<SourcesSettingsPage> {
  final Set<int> _testing = {};
  Map<String, dynamic>? _openList;
  bool _openListBusy = false;

  @override
  void initState() {
    super.initState();
    _refreshOpenList();
  }

  Future<void> _refreshOpenList() async {
    try {
      final json = await ref
          .read(apiClientProvider)
          .get<Map<String, dynamic>>('api/local/sources/managed-openlist');
      if (mounted) setState(() => _openList = json);
    } on Object {
      // Managed OpenList is optional; ignore status failures.
    }
  }

  Future<void> _startOpenList(I18n i18n) async {
    if (_openListBusy) return;
    setState(() => _openListBusy = true);
    final poll = Timer.periodic(const Duration(milliseconds: 600), (_) {
      _refreshOpenList();
    });
    try {
      final json = await ref
          .read(apiClientProvider)
          .post<Map<String, dynamic>>(
              'api/local/sources/managed-openlist/start');
      if (!mounted) return;
      setState(() {
        _openList = json;
        _openListBusy = false;
      });
      ref.invalidate(mediaSourcesProvider);
      final url = json['url'] as String? ?? '';
      final pwd = json['password'] as String? ?? '';
      await showDialog<void>(
        context: context,
        builder: (_) => _OpenListSetupDialog(url: url, password: pwd),
      );
    } on Object catch (error) {
      if (mounted) setState(() => _openListBusy = false);
      _say('${i18n.t('settings.openlistStartFailed')}: $error');
    } finally {
      poll.cancel();
    }
  }

  Future<void> _stopOpenList(I18n i18n) async {
    if (_openListBusy) return;
    setState(() => _openListBusy = true);
    try {
      await ref
          .read(apiClientProvider)
          .post<void>('api/local/sources/managed-openlist/stop');
      await _refreshOpenList();
      if (mounted) setState(() => _openListBusy = false);
      _refreshOpenList();
    } on Object catch (error) {
      if (mounted) setState(() => _openListBusy = false);
      _say('$error');
    }
  }

  void _say(String message) {
    if (!mounted) return;
    ScaffoldMessenger.of(context)
        .showSnackBar(SnackBar(content: Text(message)));
  }

  String _kindLabel(I18n i18n, String kind) => switch (kind) {
        'local' => i18n.t('settings.sourceKindLocal'),
        'webdav' || 'rclone' => i18n.t('settings.sourceKindWebdav'),
        'openlist' => i18n.t('settings.sourceKindOpenlist'),
        'smb' => i18n.t('settings.sourceKindSmb'),
        _ => kind,
      };

  IconData _kindIcon(String kind) => switch (kind) {
        'local' => Icons.folder_outlined,
        'openlist' => Icons.cloud_outlined,
        'smb' => Icons.lan_outlined,
        _ => Icons.dns_outlined,
      };

  String _summary(StoredMediaSource s) {
    if (s.kind == 'local') return s.root;
    final parts = [
      s.url,
      if (s.root.isNotEmpty && s.root != '/') s.root,
    ].where((p) => p.isNotEmpty);
    return parts.join(' · ');
  }

  Future<void> _test(I18n i18n, StoredMediaSource source) async {
    setState(() => _testing.add(source.id));
    try {
      await ref
          .read(apiClientProvider)
          .post<void>('api/local/sources/${source.id}/test');
      _say(i18n.t('settings.sourceTestOk'));
    } on ApiException catch (e) {
      _say('${i18n.t('settings.sourceTestFailed')}: ${e.message}');
    } on Object catch (e) {
      _say('${i18n.t('settings.sourceTestFailed')}: $e');
    } finally {
      if (mounted) setState(() => _testing.remove(source.id));
    }
  }

  Future<void> _edit(
    I18n i18n,
    StoredMediaSource? source, {
    String? initialKind,
    String? initialUrl,
    String? initialName,
  }) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => _SourceDialog(
        source: source,
        initialKind: initialKind,
        initialUrl: initialUrl,
        initialName: initialName,
      ),
    );
    if (saved != true) return;
    ref.invalidate(mediaSourcesProvider);
    _say(i18n.t('settings.sourceSaved'));
  }

  Future<void> _discover(I18n i18n) async {
    final picked = await showDialog<_DiscoveredSource>(
      context: context,
      builder: (_) => const _DiscoverDialog(),
    );
    if (picked == null || !mounted) return;
    await _edit(
      i18n,
      null,
      initialKind: picked.kind,
      initialUrl: picked.url,
      initialName: picked.name,
    );
  }

  Future<void> _browse(I18n i18n, StoredMediaSource source) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => _SourceBrowserDialog(source: source),
    );
    if (saved != true) return;
    ref.invalidate(mediaSourcesProvider);
    _say(i18n.t('settings.sourceSaved'));
  }

  Future<void> _importExisting(I18n i18n) async {
    try {
      final json = await ref
          .read(apiClientProvider)
          .post<Map<String, dynamic>>('api/local/sources/import-existing');
      final n = (json['imported'] as num?)?.toInt() ?? 0;
      ref.invalidate(mediaSourcesProvider);
      _say(n > 0
          ? i18n.t('settings.sourceImported', {'count': '$n'})
          : i18n.t('settings.sourceImportNone'));
    } on Object catch (error) {
      _say('$error');
    }
  }

  Future<void> _delete(I18n i18n, StoredMediaSource source) async {
    final p = LumenPalette.of(context);
    final ok = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        backgroundColor: p.overlay,
        title: Text(i18n.t('settings.sourceDelete')),
        content: Text(i18n.t('settings.sourceDeleteConfirm', {
          'name': source.name,
        })),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(false),
            child: Text(i18n.t('common.cancel')),
          ),
          TextButton(
            onPressed: () => Navigator.of(context).pop(true),
            child: Text(i18n.t('common.delete')),
          ),
        ],
      ),
    );
    if (ok != true) return;
    try {
      await ref
          .read(apiClientProvider)
          .delete<void>('api/local/sources/${source.id}');
      ref.invalidate(mediaSourcesProvider);
      _say(i18n.t('settings.sourceDeleted'));
    } on Object catch (error) {
      _say('$error');
    }
  }

  @override
  Widget build(BuildContext context) {
    final i18n = ref.watch(i18nProvider);
    final async = ref.watch(mediaSourcesProvider);
    return async.when(
      loading: () => const Center(
        child: SizedBox(
          width: 22,
          height: 22,
          child: CircularProgressIndicator(strokeWidth: 2),
        ),
      ),
      error: (error, _) => Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text('$error', style: SettingsText.secondary(context)),
            const SizedBox(height: LumenSpace.md),
            LumenButton(
              label: i18n.t('common.retry'),
              variant: LumenButtonVariant.secondary,
              size: LumenButtonSize.medium,
              onPressed: () => ref.invalidate(mediaSourcesProvider),
            ),
          ],
        ),
      ),
      data: (sources) {
        final rows = <Widget>[];
        for (final source in sources) {
          rows.add(
            SettingsRow(
              leading: Icon(
                _kindIcon(source.kind),
                color: LumenPalette.of(context).textSecondary,
              ),
              label: source.name,
              badge: _kindLabel(i18n, source.kind),
              helper: [
                if (_summary(source).isNotEmpty) _summary(source),
                if (!source.enabled) i18n.t('common.off'),
              ].where((p) => p.isNotEmpty).join(' · '),
              child: Wrap(
                spacing: LumenSpace.xs,
                runSpacing: LumenSpace.xs,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  LumenButton(
                    label: i18n.t('settings.sourceTest'),
                    variant: LumenButtonVariant.secondary,
                    size: LumenButtonSize.compact,
                    loading: _testing.contains(source.id),
                    onPressed: _testing.contains(source.id)
                        ? null
                        : () => _test(i18n, source),
                  ),
                  LumenButton(
                    label: i18n.t('settings.sourceBrowse'),
                    variant: LumenButtonVariant.ghost,
                    size: LumenButtonSize.compact,
                    onPressed: () => _browse(i18n, source),
                  ),
                  LumenButton(
                    label: i18n.t('common.edit'),
                    variant: LumenButtonVariant.ghost,
                    size: LumenButtonSize.compact,
                    onPressed: () => _edit(i18n, source),
                  ),
                  LumenButton(
                    label: i18n.t('common.delete'),
                    variant: LumenButtonVariant.ghost,
                    size: LumenButtonSize.compact,
                    onPressed: () => _delete(i18n, source),
                  ),
                ],
              ),
            ),
          );
        }
        return SettingsScroll(
          children: [
            SettingsSection(
              title: i18n.t('settings.sourcesList'),
              children: [
                SettingsRow(
                  label: i18n.t('settings.sourceImport'),
                  helper: i18n.t('settings.sourceImportHint'),
                  child: LumenButton(
                    icon: Icons.download_outlined,
                    label: i18n.t('settings.sourceImport'),
                    variant: LumenButtonVariant.secondary,
                    size: LumenButtonSize.medium,
                    onPressed: () => _importExisting(i18n),
                  ),
                ),
                SettingsRow(
                  label: i18n.t('settings.sourceDiscover'),
                  helper: i18n.t('settings.sourceDiscoverHint'),
                  child: LumenButton(
                    icon: Icons.radar,
                    label: i18n.t('settings.sourceDiscover'),
                    variant: LumenButtonVariant.secondary,
                    size: LumenButtonSize.medium,
                    onPressed: () => _discover(i18n),
                  ),
                ),
                SettingsRow(
                  label: i18n.t('settings.openlistManaged'),
                  helper: _openList?['downloading'] == true
                      ? '${i18n.t('settings.openlistDownloading')} ${_openList?['percent'] ?? 0}%'
                      : _openList?['running'] == true
                          ? '${i18n.t('settings.openlistRunning')} · ${_openList?['url'] ?? ''}'
                          : i18n.t('settings.openlistManagedHint'),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      if (_openList?['running'] == true) ...[
                        LumenButton(
                          label: i18n.t('settings.openlistManage'),
                          variant: LumenButtonVariant.secondary,
                          size: LumenButtonSize.compact,
                          onPressed: () => showDialog<void>(
                            context: context,
                            builder: (_) => _OpenListSetupDialog(
                              url: _openList?['url'] as String? ?? '',
                              password: _openList?['password'] as String? ?? '',
                            ),
                          ),
                        ),
                        const SizedBox(width: LumenSpace.xs),
                      ],
                      if (_openList?['running'] == true)
                        LumenButton(
                          label: i18n.t('settings.openlistStop'),
                          variant: LumenButtonVariant.ghost,
                          size: LumenButtonSize.compact,
                          loading: _openListBusy,
                          onPressed: _openListBusy ? null : () => _stopOpenList(i18n),
                        ),
                      const SizedBox(width: LumenSpace.xs),
                      LumenButton(
                        label: _openList?['installed'] == true
                            ? i18n.t('settings.openlistStart')
                            : i18n.t('settings.openlistInstall'),
                        variant: LumenButtonVariant.secondary,
                        size: LumenButtonSize.compact,
                        loading: _openListBusy,
                        onPressed:
                            _openListBusy || _openList?['running'] == true
                                ? null
                                : () => _startOpenList(i18n),
                      ),
                    ],
                  ),
                ),
                if (_openList?['downloading'] == true)
                  SettingsRow(
                    label: i18n.t('settings.openlistDownloading'),
                    helper: '${_openList?['percent'] ?? 0}%',
                    child: SizedBox(
                      width: SettingsMetrics.controlWidth,
                      child: LinearProgressIndicator(
                        value: ((_openList?['percent'] as num?)?.toDouble() ?? 0) /
                            100,
                        minHeight: 6,
                        borderRadius: BorderRadius.circular(999),
                      ),
                    ),
                  ),
                if (rows.isEmpty)
                  SettingsRow(
                    label: i18n.t('settings.sourceEmpty'),
                    helper: i18n.t('settings.sourceEmptyHint'),
                    child: LumenButton(
                      icon: Icons.add,
                      label: i18n.t('settings.sourceAdd'),
                      variant: LumenButtonVariant.secondary,
                      size: LumenButtonSize.medium,
                      onPressed: () => _edit(i18n, null),
                    ),
                  )
                else ...[
                  ...rows,
                  SettingsRow(
                    label: i18n.t('settings.sourceAdd'),
                    child: LumenButton(
                      icon: Icons.add,
                      label: i18n.t('settings.sourceAdd'),
                      variant: LumenButtonVariant.secondary,
                      size: LumenButtonSize.medium,
                      onPressed: () => _edit(i18n, null),
                    ),
                  ),
                ],
              ],
            ),
          ],
        );
      },
    );
  }
}

class _Field extends StatelessWidget {
  const _Field({required this.label, required this.child, this.helper});

  final String label;
  final Widget child;
  final String? helper;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: LumenSpace.md),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(label, style: SettingsText.label(context)),
          const SizedBox(height: LumenSpace.xs),
          child,
          if (helper != null && helper!.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: LumenSpace.xxs),
              child: Text(
                helper!,
                style: SettingsText.secondary(context),
              ),
            ),
        ],
      ),
    );
  }
}

class _SourceDialog extends ConsumerStatefulWidget {
  const _SourceDialog({
    this.source,
    this.initialKind,
    this.initialUrl,
    this.initialName,
  });

  final StoredMediaSource? source;
  final String? initialKind;
  final String? initialUrl;
  final String? initialName;

  @override
  ConsumerState<_SourceDialog> createState() => _SourceDialogState();
}

class _SourceDialogState extends ConsumerState<_SourceDialog> {
  late final TextEditingController _name = TextEditingController(
    text: widget.source?.name ?? widget.initialName ?? '',
  );
  late final TextEditingController _root =
      TextEditingController(text: widget.source?.root ?? '');
  late final TextEditingController _url = TextEditingController(
    text: widget.source?.url ?? widget.initialUrl ?? '',
  );
  late final TextEditingController _username =
      TextEditingController(text: widget.source?.username ?? '');
  final _password = TextEditingController();
  final _token = TextEditingController();

  late String _kind = widget.source?.kind ?? widget.initialKind ?? 'local';
  String _preset = '';
  late bool _skipTls = widget.source?.skipTlsVerify ?? false;
  late bool _enabled = widget.source?.enabled ?? true;
  bool _saving = false;
  bool _testing = false;
  String? _error;
  String? _testMessage;
  bool _testFailed = false;

  bool get _editing => widget.source != null;

  @override
  void dispose() {
    _name.dispose();
    _root.dispose();
    _url.dispose();
    _username.dispose();
    _password.dispose();
    _token.dispose();
    super.dispose();
  }

  String _configJson() {
    final cfg = <String, dynamic>{'kind': _kind};
    if (_kind == 'local') {
      cfg['root'] = _root.text.trim();
    } else if (_kind == 'openlist') {
      cfg['url'] = _url.text.trim();
      cfg['skip_tls_verify'] = _skipTls;
      if (_root.text.trim().isNotEmpty) cfg['root'] = _root.text.trim();
    } else if (_kind == 'smb') {
      cfg['url'] = _url.text.trim();
      cfg['root'] = _root.text.trim();
      cfg['username'] = _username.text.trim();
    } else {
      cfg['url'] = _url.text.trim();
      cfg['root'] = _root.text.trim();
      cfg['username'] = _username.text.trim();
      cfg['skip_tls_verify'] = _skipTls;
    }
    return jsonEncode(cfg);
  }

  String _secretJson() {
    final secret = <String, String>{};
    if (_kind == 'openlist') {
      if (_token.text.isNotEmpty) secret['token'] = _token.text;
    } else if (_kind != 'local' && _password.text.isNotEmpty) {
      secret['password'] = _password.text;
    }
    return secret.isEmpty ? '' : jsonEncode(secret);
  }

  Map<String, dynamic> _body() {
    final secret = _secretJson();
    return {
      'id': widget.source?.id ?? 0,
      'kind': _kind,
      'name': _name.text.trim(),
      'config_json': _configJson(),
      if (secret.isNotEmpty) 'secret_json': secret,
      'enabled': _enabled,
    };
  }

  String? _validate(I18n i18n) {
    if (_name.text.trim().isEmpty) {
      return i18n.t('settings.sourceNameRequired');
    }
    if (_kind == 'local') {
      if (_root.text.trim().isEmpty) {
        return i18n.t('settings.sourceRootRequired');
      }
    } else if (_url.text.trim().isEmpty) {
      return i18n.t('settings.sourceUrlRequired');
    }
    return null;
  }

  Future<void> _test() async {
    if (_testing) return;
    final i18n = ref.read(i18nProvider);
    final invalid = _validate(i18n);
    if (invalid != null) {
      setState(() {
        _error = invalid;
        _testMessage = null;
      });
      return;
    }
    setState(() {
      _testing = true;
      _error = null;
      _testMessage = null;
    });
    try {
      await ref
          .read(apiClientProvider)
          .post<void>('api/local/sources/test', body: _body());
      if (!mounted) return;
      setState(() {
        _testing = false;
        _testMessage = i18n.t('settings.sourceTestOk');
        _testFailed = false;
      });
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _testing = false;
        _testMessage = '${i18n.t('settings.sourceTestFailed')}: ${e.message}';
        _testFailed = true;
      });
    } on Object catch (e) {
      if (!mounted) return;
      setState(() {
        _testing = false;
        _testMessage = '${i18n.t('settings.sourceTestFailed')}: $e';
        _testFailed = true;
      });
    }
  }

  Future<void> _save() async {
    if (_saving) return;
    final i18n = ref.read(i18nProvider);
    final invalid = _validate(i18n);
    if (invalid != null) {
      setState(() => _error = invalid);
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    final api = ref.read(apiClientProvider);
    try {
      final id = widget.source?.id ?? 0;
      if (id > 0) {
        await api.put<void>('api/local/sources/$id', body: _body());
      } else {
        await api.post<void>('api/local/sources', body: _body());
      }
      ref.invalidate(mediaSourcesProvider);
      if (mounted) Navigator.of(context).pop(true);
    } on Object catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _error = error is ApiException ? error.message : '$error';
      });
    }
  }

  Future<void> _pickLocalFolder() async {
    try {
      final path = await getDirectoryPath();
      if (path == null || path.isEmpty || !mounted) return;
      setState(() {
        _root.text = path;
        _testMessage = null;
        _error = null;
      });
    } on Object {
      // Platform picker unavailable; the path field remains editable.
    }
  }

  @override
  Widget build(BuildContext context) {
    final i18n = ref.watch(i18nProvider);
    final p = LumenPalette.of(context);
    final editing = _editing;
    final kinds = const ['local', 'webdav', 'openlist', 'smb'];
    return AlertDialog(
      backgroundColor: p.overlay,
      title: Text(i18n.t(editing ? 'settings.sourceEdit' : 'settings.sourceAdd')),
      content: SizedBox(
        width: 520,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _Field(
                label: i18n.t('settings.sourceName'),
                child: LumenTextField(controller: _name, hint: 'NAS'),
              ),
              if (!editing)
                _Field(
                  label: i18n.t('settings.sourcePreset'),
                  child: SettingsSelect<String>(
                    value: _preset,
                    options: [
                      ('', i18n.t('settings.sourcePresetCustom')),
                      ('smb', i18n.t('settings.sourcePresetSmb')),
                      ('synology', i18n.t('settings.sourcePresetSynology')),
                      ('nextcloud', i18n.t('settings.sourcePresetNextcloud')),
                      ('alist', i18n.t('settings.sourcePresetAlist')),
                      ('rclone', i18n.t('settings.sourcePresetRclone')),
                      ('openlist', i18n.t('settings.sourcePresetOpenList')),
                    ],
                    onChanged: (v) => setState(() {
                      _preset = v;
                      switch (v) {
                        case 'smb':
                          _kind = 'smb';
                          _url.text = 'smb://192.168.1.10/share';
                        case 'synology':
                          _kind = 'webdav';
                          _url.text = 'http://192.168.1.10:5005';
                        case 'nextcloud':
                          _kind = 'webdav';
                          _url.text =
                              'https://cloud.example.com/remote.php/dav/files/USERNAME';
                        case 'alist':
                          _kind = 'webdav';
                          _url.text = 'http://192.168.1.10:5244/dav';
                        case 'rclone':
                          _kind = 'webdav';
                          _url.text = 'http://127.0.0.1:8080';
                        case 'openlist':
                          _kind = 'openlist';
                          _url.text = 'http://127.0.0.1:5244';
                      }
                    }),
                  ),
                ),
              _Field(
                label: i18n.t('settings.sourceKind'),
                child: SettingsSelect<String>(
                  value: _kind,
                  options: [
                    for (final k in kinds)
                      (k, i18n.t(switch (k) {
                        'local' => 'settings.sourceKindLocal',
                        'openlist' => 'settings.sourceKindOpenlist',
                        'smb' => 'settings.sourceKindSmb',
                        _ => 'settings.sourceKindWebdav',
                      })),
                  ],
                  onChanged: (v) => setState(() {
                    _kind = v;
                    _testMessage = null;
                    _error = null;
                  }),
                ),
              ),
              if (_kind == 'local')
                _Field(
                  label: i18n.t('settings.sourceLocalRoot'),
                  child: Row(
                    children: [
                      Expanded(
                        child: LumenTextField(
                          controller: _root,
                          hint: Platform.isWindows ? r'D:\Media' : '/media',
                        ),
                      ),
                      const SizedBox(width: LumenSpace.sm),
                      LumenButton(
                        icon: Icons.folder_open_outlined,
                        label: i18n.t('settings.sourceBrowse'),
                        variant: LumenButtonVariant.secondary,
                        size: LumenButtonSize.medium,
                        onPressed: _pickLocalFolder,
                      ),
                    ],
                  ),
                )
              else ...[
                _Field(
                  label: i18n.t('settings.sourceUrl'),
                  child: LumenTextField(
                    controller: _url,
                    hint: _kind == 'openlist'
                        ? 'http://127.0.0.1:5244'
                        : _kind == 'smb'
                            ? r'smb://192.168.1.10/share'
                            : 'https://nas.example.com/dav',
                  ),
                ),
                if (_kind != 'openlist')
                  _Field(
                    label: i18n.t('settings.sourceRoot'),
                    helper: i18n.t('settings.sourceRootHint'),
                    child: LumenTextField(
                      controller: _root,
                      hint: _kind == 'smb' ? i18n.t('settings.sourceRootHint') : '/',
                    ),
                  ),
                if (_kind == 'openlist' || _kind == 'webdav')
                  _Field(
                    label: i18n.t('settings.sourceSkipTls'),
                    child: Align(
                      alignment: Alignment.centerLeft,
                      child: LumenSwitch(
                        value: _skipTls,
                        onChanged: (v) => setState(() => _skipTls = v),
                      ),
                    ),
                  ),
                if (_kind == 'webdav' || _kind == 'smb') ...[
                  _Field(
                    label: i18n.t('settings.sourceUsername'),
                    child: LumenTextField(controller: _username),
                  ),
                  _Field(
                    label: i18n.t('settings.sourcePassword'),
                    child: LumenTextField(
                      controller: _password,
                      obscure: true,
                      hint: editing ? i18n.t('settings.sourceSecretKeep') : null,
                    ),
                  ),
                ],
                if (_kind == 'openlist')
                  _Field(
                    label: i18n.t('settings.sourceToken'),
                    child: LumenTextField(
                      controller: _token,
                      obscure: true,
                      hint: editing ? i18n.t('settings.sourceSecretKeep') : null,
                    ),
                  ),
              ],
              _Field(
                label: i18n.t('settings.sourceEnabled'),
                child: Align(
                  alignment: Alignment.centerLeft,
                  child: LumenSwitch(
                    value: _enabled,
                    onChanged: (v) => setState(() => _enabled = v),
                  ),
                ),
              ),
              if (_testMessage case final message?)
                Padding(
                  padding: const EdgeInsets.only(top: LumenSpace.xs),
                  child: Text(
                    message,
                    style: LumenType.caption.copyWith(
                      color: _testFailed ? p.danger : p.accent,
                    ),
                  ),
                ),
              if (_error case final error?)
                Padding(
                  padding: const EdgeInsets.only(top: LumenSpace.xs),
                  child: Text(
                    error,
                    style: LumenType.caption.copyWith(color: p.danger),
                  ),
                ),
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: _saving || _testing
              ? null
              : () => Navigator.of(context).pop(false),
          child: Text(i18n.t('common.cancel')),
        ),
        LumenButton(
          label: i18n.t('settings.sourceTest'),
          variant: LumenButtonVariant.secondary,
          size: LumenButtonSize.medium,
          loading: _testing,
          onPressed: _testing || _saving ? null : _test,
        ),
        LumenButton(
          label: i18n.t('common.save'),
          size: LumenButtonSize.medium,
          loading: _saving,
          onPressed: _saving || _testing ? null : _save,
        ),
      ],
    );
  }
}

class _SourceBrowserDialog extends ConsumerStatefulWidget {
  const _SourceBrowserDialog({required this.source});

  final StoredMediaSource source;

  @override
  ConsumerState<_SourceBrowserDialog> createState() =>
      _SourceBrowserDialogState();
}

class _SourceBrowserDialogState extends ConsumerState<_SourceBrowserDialog> {
  String _path = '/';
  List<SourceEntry> _entries = const [];
  bool _loading = true;
  bool _picking = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load('/');
  }

  Future<void> _load(String path) async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final json = await ref.read(apiClientProvider).get<Map<String, dynamic>>(
            'api/local/sources/${widget.source.id}/browse',
            query: {'path': path},
          );
      final raw = json['entries'];
      final entries = <SourceEntry>[
        if (raw is List)
          for (final item in raw)
            if (item is Map)
              SourceEntry.fromJson(Map<String, dynamic>.from(item)),
      ];
      entries.sort((a, b) {
        if (a.isDir != b.isDir) return a.isDir ? -1 : 1;
        return a.name.toLowerCase().compareTo(b.name.toLowerCase());
      });
      if (!mounted) return;
      setState(() {
        _path = path;
        _entries = entries;
        _loading = false;
      });
    } on Object catch (error) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = error is ApiException ? error.message : '$error';
      });
    }
  }

  String get _parent {
    if (_path == '/' || _path.isEmpty) return '/';
    final trimmed = _path.replaceAll(RegExp(r'/+$'), '');
    final idx = trimmed.lastIndexOf('/');
    if (idx <= 0) return '/';
    return trimmed.substring(0, idx);
  }

  String _enteredPath(SourceEntry entry) {
    if (entry.path.startsWith('/')) return entry.path;
    if (_path == '/' || _path.isEmpty) return '/${entry.path}';
    return '${_path.replaceAll(RegExp(r'/+$'), '')}/${entry.path}';
  }

  String _pickedRoot() {
    final current = _path;
    final existing = widget.source.root.trim();
    if (widget.source.kind == 'local') {
      final base = existing.isEmpty
          ? ''
          : existing.replaceAll(RegExp(r'[\\/]+$'), '');
      if (current == '/' || current.isEmpty) return base;
      final rel = current.substring(1).replaceAll('/', Platform.pathSeparator);
      if (base.isEmpty) return rel;
      return '$base${Platform.pathSeparator}$rel';
    }
    String join(String a, String b) {
      final left = a.replaceAll(RegExp(r'/+$'), '');
      final right = b.replaceAll(RegExp(r'^/+'), '');
      if (left.isEmpty || left == '/') return '/$right';
      if (right.isEmpty) return left.startsWith('/') ? left : '/$left';
      return '$left/$right';
    }

    var root = join(existing, current);
    if (root.isEmpty) root = '/';
    return root;
  }

  Future<void> _pick() async {
    if (_picking) return;
    setState(() => _picking = true);
    final cfg = Map<String, dynamic>.from(widget.source.config);
    cfg['kind'] = widget.source.kind;
    cfg['root'] = _pickedRoot();
    try {
      await ref.read(apiClientProvider).put<void>(
        'api/local/sources/${widget.source.id}',
        body: {
          'id': widget.source.id,
          'kind': widget.source.kind,
          'name': widget.source.name,
          'config_json': jsonEncode(cfg),
          'enabled': widget.source.enabled,
        },
      );
      ref.invalidate(mediaSourcesProvider);
      if (mounted) Navigator.of(context).pop(true);
    } on Object catch (error) {
      if (!mounted) return;
      setState(() {
        _picking = false;
        _error = error is ApiException ? error.message : '$error';
      });
    }
  }

  static bool _isOpenListStorageError(String error) {
    final lower = error.toLowerCase();
    return lower.contains('storage not found') ||
        lower.contains('please add a storage') ||
        lower.contains('failed get storage');
  }

  String _friendlyError(I18n i18n, String error) {
    if (_isOpenListStorageError(error)) {
      return i18n.t('settings.openlistNoStorage');
    }
    return error;
  }

  Future<void> _openAdmin(I18n i18n) async {
    final raw = widget.source.url.trim();
    if (raw.isEmpty) return;
    try {
      final ok = await launchUrl(
        Uri.parse(raw),
        mode: LaunchMode.externalApplication,
      );
      if (!ok && mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('${i18n.t('settings.openlistOpenAdminFailed')}: $raw')),
        );
      }
    } on Object {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('${i18n.t('settings.openlistOpenAdminFailed')}: $raw')),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final i18n = ref.watch(i18nProvider);
    final p = LumenPalette.of(context);
    return AlertDialog(
      backgroundColor: p.overlay,
      title: Text(
        '${i18n.t('settings.sourceBrowseTitle')} · ${widget.source.name}',
      ),
      content: SizedBox(
        width: 560,
        height: 420,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                IconButton(
                  icon: const Icon(Icons.arrow_upward),
                  tooltip: i18n.t('settings.sourceBrowseParent'),
                  onPressed: _path == '/' ? null : () => _load(_parent),
                ),
                Expanded(
                  child: Text(
                    _path,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: SettingsText.body(context),
                  ),
                ),
                if (_loading)
                  const SizedBox(
                    width: 16,
                    height: 16,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  ),
              ],
            ),
            const SizedBox(height: LumenSpace.sm),
            Expanded(
              child: _error != null
                  ? Center(
                      child: Padding(
                        padding: const EdgeInsets.all(LumenSpace.md),
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Text(
                              _friendlyError(i18n, _error!),
                              textAlign: TextAlign.center,
                              style: LumenType.caption.copyWith(
                                color: _isOpenListStorageError(_error!)
                                    ? p.textSecondary
                                    : p.danger,
                              ),
                            ),
                            if (_isOpenListStorageError(_error!)) ...[
                              const SizedBox(height: LumenSpace.md),
                              LumenButton(
                                icon: Icons.open_in_new,
                                label: i18n.t('settings.openlistOpenAdmin'),
                                size: LumenButtonSize.medium,
                                onPressed: () => _openAdmin(i18n),
                              ),
                            ],
                          ],
                        ),
                      ),
                    )
                  : _entries.isEmpty
                      ? Center(
                          child: Text(
                            i18n.t('settings.sourceBrowseEmpty'),
                            style: SettingsText.secondary(context),
                          ),
                        )
                      : ListView.builder(
                          itemCount: _entries.length,
                          itemBuilder: (context, index) {
                            final entry = _entries[index];
                            return ListTile(
                              dense: true,
                              leading: Icon(
                                entry.isDir
                                    ? Icons.folder_outlined
                                    : Icons.insert_drive_file_outlined,
                                color: entry.isDir
                                    ? p.accent
                                    : p.textTertiary,
                              ),
                              title: Text(
                                entry.name,
                                style: SettingsText.body(context).copyWith(
                                  color:
                                      entry.isDir ? p.textPrimary : p.textSecondary,
                                ),
                              ),
                              onTap: entry.isDir
                                  ? () => _load(_enteredPath(entry))
                                  : null,
                            );
                          },
                        ),
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: _picking ? null : () => Navigator.of(context).pop(false),
          child: Text(i18n.t('common.cancel')),
        ),
        LumenButton(
          label: i18n.t('settings.sourceBrowsePick'),
          size: LumenButtonSize.medium,
          loading: _picking,
          onPressed: _loading || _picking ? null : _pick,
        ),
      ],
    );
  }
}


class _DiscoveredSource {
  const _DiscoveredSource({
    required this.name,
    required this.kind,
    required this.url,
    required this.origin,
    this.host = '',
    this.port = 0,
  });

  final String name;
  final String kind;
  final String url;
  final String origin;
  final String host;
  final int port;

  factory _DiscoveredSource.fromJson(Map<String, dynamic> json) =>
      _DiscoveredSource(
        name: json['name'] as String? ?? '',
        kind: json['kind'] as String? ?? '',
        url: json['url'] as String? ?? '',
        origin: json['origin'] as String? ?? '',
        host: json['host'] as String? ?? '',
        port: (json['port'] as num?)?.toInt() ?? 0,
      );
}

class _DiscoverDialog extends ConsumerStatefulWidget {
  const _DiscoverDialog();

  @override
  ConsumerState<_DiscoverDialog> createState() => _DiscoverDialogState();
}

class _DiscoverDialogState extends ConsumerState<_DiscoverDialog> {
  List<_DiscoveredSource> _items = const [];
  bool _loading = true;
  String? _error;

  @override
  void initState() {
    super.initState();
    _scan();
  }

  Future<void> _scan() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final json = await ref
          .read(apiClientProvider)
          .get<Map<String, dynamic>>('api/local/sources/discover');
      final raw = json['items'];
      final items = <_DiscoveredSource>[
        if (raw is List)
          for (final item in raw)
            if (item is Map)
              _DiscoveredSource.fromJson(Map<String, dynamic>.from(item)),
      ];
      if (!mounted) return;
      setState(() {
        _items = items;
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

  @override
  Widget build(BuildContext context) {
    final i18n = ref.watch(i18nProvider);
    final p = LumenPalette.of(context);
    return AlertDialog(
      backgroundColor: p.overlay,
      title: Text(i18n.t('settings.sourceDiscover')),
      content: SizedBox(
        width: 520,
        height: 360,
        child: _loading
            ? const Center(child: CircularProgressIndicator())
            : _error != null
                ? Center(
                    child: Text(
                      '${i18n.t('settings.sourceDiscoverFailed')}: $_error',
                      style: LumenType.caption.copyWith(color: p.danger),
                    ),
                  )
                : _items.isEmpty
                    ? Center(
                        child: Text(
                          i18n.t('settings.sourceDiscoverEmpty'),
                          style: SettingsText.secondary(context),
                        ),
                      )
                    : ListView.builder(
                        itemCount: _items.length,
                        itemBuilder: (context, index) {
                          final item = _items[index];
                          final usable = const ['smb', 'webdav', 'openlist']
                                  .contains(item.kind) &&
                              item.url.isNotEmpty;
                          return ListTile(
                            leading: Icon(
                              usable ? Icons.dns_outlined : Icons.cast_outlined,
                            ),
                            title: Text(item.name.isEmpty ? item.url : item.name),
                            subtitle: Text(
                              [
                                item.kind.toUpperCase(),
                                item.url,
                                item.origin,
                              ].where((s) => s.isNotEmpty).join(' · '),
                              maxLines: 2,
                              overflow: TextOverflow.ellipsis,
                            ),
                            trailing: usable
                                ? LumenButton(
                                    label: i18n.t('settings.sourceUse'),
                                    variant: LumenButtonVariant.secondary,
                                    size: LumenButtonSize.compact,
                                    onPressed: () =>
                                        Navigator.of(context).pop(item),
                                  )
                                : Text(
                                    item.kind == 'emby'
                                        ? i18n.t('settings.sourceEmbyHint')
                                        : i18n.t('settings.sourceUpnpUnsupported'),
                                    style: SettingsText.secondary(context),
                                  ),
                          );
                        },
                      ),
      ),
      actions: [
        TextButton(
          onPressed: _loading ? null : _scan,
          child: Text(i18n.t('common.retry')),
        ),
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: Text(i18n.t('common.cancel')),
        ),
      ],
    );
  }
}


/// Guided first-run dialog for the managed OpenList sidecar: shows the admin
/// URL/password, opens the web console, and explains the one-time cloud-drive
/// setup before returning to MeowFlix.
class _OpenListSetupDialog extends StatelessWidget {
  const _OpenListSetupDialog({required this.url, required this.password});

  final String url;
  final String password;

  Future<void> _copy(BuildContext context, String text) async {
    await Clipboard.setData(ClipboardData(text: text));
    if (!context.mounted) return;
    ScaffoldMessenger.maybeOf(context)?.showSnackBar(
      const SnackBar(content: Text('已复制')),
    );
  }

  Future<void> _open(BuildContext context) async {
    try {
      await launchUrl(Uri.parse(url), mode: LaunchMode.externalApplication);
    } on Object {
      // ignore launch failure; the URL is shown for manual copy anyway.
    }
  }

  @override
  Widget build(BuildContext context) {
    final i18n = ProviderScope.containerOf(context)
        .read(i18nProvider);
    final p = LumenPalette.of(context);
    return AlertDialog(
      backgroundColor: p.overlay,
      title: Text(i18n.t('settings.openlistReadyTitle')),
      content: SizedBox(
        width: 520,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(i18n.t('settings.openlistReadySteps')),
            const SizedBox(height: LumenSpace.md),
            _kv(context, i18n.t('settings.openlistAdminURL'), url, copy: true),
            const SizedBox(height: LumenSpace.xs),
            _kv(context, i18n.t('settings.openlistAdminUser'), 'admin'),
            const SizedBox(height: LumenSpace.xs),
            _kv(
              context,
              i18n.t('settings.openlistAdminPassword'),
              password,
              copy: password.isNotEmpty,
            ),
            const SizedBox(height: LumenSpace.md),
            Text(
              i18n.t('settings.openlistReadyAfter'),
              style: SettingsText.secondary(context),
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: Text(i18n.t('common.cancel')),
        ),
        LumenButton(
          icon: Icons.open_in_new,
          label: i18n.t('settings.openlistOpenAdmin'),
          size: LumenButtonSize.medium,
          onPressed: () => _open(context),
        ),
      ],
    );
  }

  Widget _kv(
    BuildContext context,
    String label,
    String value, {
    bool copy = false,
  }) {
    return Row(
      children: [
        SizedBox(
          width: 90,
          child: Text(label, style: SettingsText.secondary(context)),
        ),
        Expanded(
          child: SelectableText(
            value,
            style: SettingsText.body(context),
          ),
        ),
        if (copy)
          IconButton(
            icon: const Icon(Icons.copy, size: 16),
            onPressed: () => _copy(context, value),
          ),
      ],
    );
  }
}
