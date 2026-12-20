import 'package:material_ui/material_ui.dart';
import 'package:media_kit/media_kit.dart';
import 'package:media_kit_video/media_kit_video.dart';

/// One audio track exposed by the engine.
class PlaybackAudioTrack {
  const PlaybackAudioTrack({
    required this.id,
    this.title = '',
    this.language = '',
    this.codec = '',
    this.selected = false,
  });

  final int id;
  final String title;
  final String language;
  final String codec;
  final bool selected;
}

/// One subtitle track exposed by the engine.
class PlaybackSubtitleTrack {
  const PlaybackSubtitleTrack({
    required this.id,
    this.title = '',
    this.language = '',
    this.codec = '',
    this.selected = false,
  });

  final String id;
  final String title;
  final String language;
  final String codec;
  final bool selected;
}

/// Subtitle rendering style applied to libmpv.
class SubtitleStyle {
  const SubtitleStyle({
    this.fontSize = 55,
    this.outline = 3.0,
    this.color = '#FFFFFFFF',
    this.position = 'bottom',
    this.assOriginal = true,
  });

  final double fontSize;
  final double outline;
  final String color;
  final String position; // bottom | top
  final bool assOriginal;

  Map<String, dynamic> toJson() => {
        'font_size': fontSize,
        'outline': outline,
        'color': color,
        'position': position,
        'ass_original': assOriginal,
      };

  factory SubtitleStyle.fromJson(Map<String, dynamic> json) => SubtitleStyle(
        fontSize: (json['font_size'] as num?)?.toDouble() ?? 55,
        outline: (json['outline'] as num?)?.toDouble() ?? 3.0,
        color: json['color'] as String? ?? '#FFFFFFFF',
        position: json['position'] as String? ?? 'bottom',
        assOriginal: json['ass_original'] as bool? ?? true,
      );
}

/// The renderer behind the built-in player. Tests provide a fake; production
/// uses [MediaKitPlayerEngine] (libmpv through media_kit).
abstract class PlayerEngine {
  Stream<Duration> get positionStream;
  Stream<Duration> get durationStream;
  Stream<bool> get playingStream;
  Stream<void> get completedStream;
  Stream<String> get errorStream;
  Stream<List<PlaybackAudioTrack>> get audioTracksStream;
  Stream<List<PlaybackSubtitleTrack>> get subtitleTracksStream;

  Widget buildVideo();

  Future<void> open(String path, {double start = 0});
  Future<void> play();
  Future<void> pause();
  Future<void> seek(Duration position);
  Future<void> setVolume(double volume); // 0..100
  Future<void> selectAudioTrack(int id);
  Future<void> selectSubtitleTrack(String id);
  Future<void> selectExternalSubtitle(String path, {String title = '', String language = ''});
  Future<void> disableSubtitle();
  Future<void> setSubtitleDelay(double seconds);
  Future<void> applySubtitleStyle(SubtitleStyle style);
  Future<void> dispose();
}

/// libmpv-backed engine rendered into a Flutter texture.
class MediaKitPlayerEngine implements PlayerEngine {
  MediaKitPlayerEngine() {
    // libass renders ASS/SSA/PGS/SRT natively inside libmpv and honours the
    // sub-* style options. With libass off media_kit overlays a Flutter
    // SubtitleView with its own background box, which breaks ASS styling and
    // subtitle disabling.
    _player = Player(
      configuration: const PlayerConfiguration(libass: true),
    );
    _videoController = VideoController(_player);
  }

  late final Player _player;
  late final VideoController _videoController;

  @override
  Stream<Duration> get positionStream => _player.stream.position;
  @override
  Stream<Duration> get durationStream => _player.stream.duration;
  @override
  Stream<bool> get playingStream => _player.stream.playing;
  @override
  Stream<void> get completedStream =>
      _player.stream.completed.where((done) => done).map<void>((_) {});
  @override
  Stream<String> get errorStream => _player.stream.error;
  @override
  Stream<List<PlaybackSubtitleTrack>> get subtitleTracksStream =>
      _player.stream.tracks.map((tracks) {
        final selected = _player.state.track.subtitle.id;
        final out = <PlaybackSubtitleTrack>[];
        for (final t in tracks.subtitle) {
          if (t.id == 'auto' || t.id == 'no') continue;
          out.add(PlaybackSubtitleTrack(
            id: t.id,
            title: t.title ?? '',
            language: t.language ?? '',
            codec: t.codec ?? '',
            selected: t.id == selected,
          ));
        }
        return out;
      });

  NativePlayer? get _native =>
      _player.platform is NativePlayer ? _player.platform as NativePlayer : null;
  @override
  Stream<List<PlaybackAudioTrack>> get audioTracksStream =>
      _player.stream.tracks.map((tracks) {
        final selected = int.tryParse(_player.state.track.audio.id);
        final out = <PlaybackAudioTrack>[];
        for (final t in tracks.audio) {
          final id = int.tryParse(t.id);
          if (id == null) continue;
          out.add(PlaybackAudioTrack(
            id: id,
            title: t.title ?? '',
            language: t.language ?? '',
            codec: t.codec ?? '',
            selected: id == selected,
          ));
        }
        return out;
      });

  @override
  Widget buildVideo() => Video(
        controller: _videoController,
        controls: NoVideoControls,
        fill: Colors.black,
      );

  @override
  Future<void> open(String path, {double start = 0}) async {
    await _applyDefaultSubtitleStyle();
    final media = Media(
      path,
      start: start > 0
          ? Duration(milliseconds: (start * 1000).round())
          : null,
    );
    await _player.open(media, play: true);
  }

  /// Default look like the external mpv: white text, black outline, no
  /// background box, bottom-centered.
  Future<void> _applyDefaultSubtitleStyle() async {
    final native = _native;
    if (native == null) return;
    await native.setProperty('sub-border-style', 'outline-and-shadow');
    await native.setProperty('sub-back-color', '#00000000');
    await native.setProperty('sub-color', '#FFFFFFFF');
    await native.setProperty('sub-border-color', '#FF000000');
    await native.setProperty('sub-border-size', '3');
    await native.setProperty('sub-font-size', '55');
    await native.setProperty('sub-margin-y', '34');
    // Match external mpv defaults: keep ASS/SSA styles intact (effects,
    // positioning, fonts); plain SRT uses the options above.
    await native.setProperty('sub-ass-style-overrides', '');
    await native.setProperty('sub-ass-override', 'scale');
  }

  @override
  Future<void> play() => _player.play();
  @override
  Future<void> pause() => _player.pause();
  @override
  Future<void> seek(Duration position) => _player.seek(position);
  @override
  Future<void> setVolume(double volume) => _player.setVolume(volume);
  @override
  Future<void> selectAudioTrack(int id) async {
    for (final t in _player.state.tracks.audio) {
      if (int.tryParse(t.id) == id) {
        await _player.setAudioTrack(t);
        return;
      }
    }
  }
  @override
  Future<void> selectSubtitleTrack(String id) async {
    for (final t in _player.state.tracks.subtitle) {
      if (t.id == id) {
        await _player.setSubtitleTrack(t);
        return;
      }
    }
  }

  @override
  Future<void> selectExternalSubtitle(String path,
      {String title = '', String language = ''}) async {
    await _player.setSubtitleTrack(
      SubtitleTrack.uri(path, title: title, language: language),
    );
  }

  @override
  Future<void> disableSubtitle() => _player.setSubtitleTrack(SubtitleTrack.no());

  @override
  Future<void> setSubtitleDelay(double seconds) async {
    await _native?.setProperty('sub-delay', seconds.toStringAsFixed(2));
  }

  @override
  Future<void> applySubtitleStyle(SubtitleStyle style) async {
    final native = _native;
    if (native == null) return;
    await native.setProperty('sub-border-style', 'outline-and-shadow');
    await native.setProperty('sub-back-color', '#00000000');
    await native.setProperty('sub-border-color', '#FF000000');
    await native.setProperty('sub-font-size', style.fontSize.toStringAsFixed(0));
    await native.setProperty('sub-border-size', style.outline.toStringAsFixed(1));
    await native.setProperty('sub-color', style.color);
    await native.setProperty('sub-margin-y', style.position == 'top' ? '40' : '34');
    if (style.assOriginal) {
      await native.setProperty('sub-ass-style-overrides', '');
      await native.setProperty('sub-ass-override', 'scale');
    } else {
      await native.setProperty('sub-ass-style-overrides', 'BorderStyle=1');
      await native.setProperty('sub-ass-override', 'force');
    }
  }

  @override
  Future<void> dispose() => _player.dispose();
}
