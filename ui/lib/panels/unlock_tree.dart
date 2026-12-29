// The unlock tree view (card unlocktreeview, design docs/ui-unlock-tree.md): a tab per branch, a scrollable canvas of
// nodes with a line from each prerequisite, and a detail pane with Buy (confirm first) and Switch. Everything shown comes off
// GET /api/automation/tree: a node sits at its `pos` cell, or auto-flows into the next free cell when the data names none;
// a line is drawn only for a `prereq` the bot sent. State is a word first and a colour second. Reached from the Live
// header chip and the Automation card (UnlockTreeRoute).
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../state/unlock_tree_model.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';

/// Pushes the tree page on [context]'s navigator.
void openUnlockTree(BuildContext context, UnlockTreeModel model) {
  Navigator.of(context).push(
    PageRouteBuilder<void>(
      pageBuilder: (c, _, _) => UnlockTreePage(model: model),
      transitionDuration: Duration.zero,
      reverseTransitionDuration: Duration.zero,
    ),
  );
}

const _cellW = 176.0, _cellH = 104.0, _nodeW = 152.0, _nodeH = 76.0;

/// Cell of every node: its own `pos`, else the next free cell in reading order (columns = the widest `pos` row, at least 3).
/// A second node on an occupied cell auto-flows too, so nothing hides another.
Map<String, (int, int)> layoutCells(List<TreeNode> nodes) {
  final cells = <String, (int, int)>{};
  final used = <(int, int)>{};
  var cols = 3;
  for (final n in nodes) {
    if (n.hasPos && !used.contains((n.col!, n.row!))) {
      cells[n.id] = (n.col!, n.row!);
      used.add((n.col!, n.row!));
      if (n.col! + 1 > cols) cols = n.col! + 1;
    }
  }
  var i = 0;
  for (final n in nodes) {
    if (cells.containsKey(n.id)) continue;
    while (used.contains((i % cols, i ~/ cols))) {
      i++;
    }
    final c = (i % cols, i ~/ cols);
    cells[n.id] = c;
    used.add(c);
  }
  return cells;
}

String stateWord(TreeNode n) => switch (n.state) {
  'available' => 'Ready to buy',
  'owned' => 'On',
  'off' => 'Off',
  'planned' => 'Planned',
  _ => 'Locked',
};

class UnlockTreePage extends StatefulWidget {
  const UnlockTreePage({super.key, required this.model});
  final UnlockTreeModel model;

  @override
  State<UnlockTreePage> createState() => _UnlockTreePageState();
}

class _UnlockTreePageState extends State<UnlockTreePage> {
  String _tab = '', _sel = '', _armed = '';

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.model,
    builder: (c, _) {
      final t = TokenScope.of(c);
      final v = widget.model.view;
      return Container(
        color: t.color('bg'),
        padding: EdgeInsets.all(t.space('x3')),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                PanelButton(
                  'Back',
                  () => Navigator.of(c).maybePop(),
                  semanticLabel: 'Back to the dashboard',
                ),
                SizedBox(width: t.space('x3')),
                Text(
                  'Unlock tree',
                  style: TextStyle(
                    color: t.color('text'),
                    fontSize: t.type('title'),
                  ),
                ),
              ],
            ),
            SizedBox(height: t.space('x2')),
            Expanded(child: v == null ? _empty(t) : _body(c, t, v)),
          ],
        ),
      );
    },
  );

  Widget _empty(Tokens t) => Align(
    alignment: Alignment.topLeft,
    child: Line(
      widget.model.loader.error.isEmpty
          ? 'Loading the unlock tree...'
          : 'The unlock tree is not available from this bot.',
      dim: true,
    ),
  );

  Widget _body(BuildContext c, Tokens t, TreeView v) {
    // The view branch has no nodes yet: its tab is left out rather than shown empty.
    final tabs = [
      for (final b in v.branches)
        if (v.inBranch(b.id).isNotEmpty) b,
    ];
    if (tabs.isEmpty) return Line('Nothing to show yet.', dim: true);
    final tab = tabs.any((b) => b.id == _tab) ? _tab : tabs.first.id;
    final nodes = v.inBranch(tab);
    final node = nodes.where((n) => n.id == _sel).firstOrNull;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Wrap(
          spacing: t.space('x2'),
          children: [
            for (final b in tabs)
              _Tab(
                b.title.isEmpty ? b.id : b.title,
                selected: b.id == tab,
                onTap: () => setState(() {
                  _tab = b.id;
                  _sel = '';
                  _armed = '';
                }),
              ),
          ],
        ),
        SizedBox(height: t.space('x2')),
        Expanded(
          child: _Canvas(
            nodes: nodes,
            selected: _sel,
            onSelect: (id) => setState(() {
              _sel = id;
              _armed = '';
              widget.model.clearChoice();
            }),
          ),
        ),
        SizedBox(height: t.space('x2')),
        if (node != null)
          _detail(c, t, v, node)
        else
          Line('Select a node for its feat and price.', dim: true, small: true),
      ],
    );
  }

  Widget _detail(BuildContext c, Tokens t, TreeView v, TreeNode n) {
    final m = widget.model;
    final isCap = n.branch == 'cap';
    final lines = <String>[
      if (n.isTeaser)
        n.teaser.isEmpty ? 'Planned, not available yet.' : n.teaser
      else if (n.text.isNotEmpty)
        n.text,
      if (n.featText.isNotEmpty)
        'Feat: ${n.featText}${n.progress.isEmpty ? '' : ' (have ${n.progress})'}',
      if (isCap && n.capMinutes != null)
        'Play-time cap ${_span(n.capMinutes!)}${v.capCurrent == n.id
            ? ', current step'
            : v.capNext == n.id
            ? ', next step'
            : ''}',
      if (n.prices.isNotEmpty)
        'Price: ${[for (final p in n.prices) '${p.label}${p.scope.isEmpty ? '' : ' per ${p.scope}'}'].join(' or ')}'
            '${n.pricesNote.isEmpty ? '' : ' (${n.pricesNote})'}',
      if (n.state == 'locked' && n.why.isNotEmpty) n.why,
    ];
    final choosing = m.chooseFor == n.id;
    return Semantics(
      container: true,
      label: '${n.title}: ${stateWord(n)}',
      child: Container(
        key: const ValueKey('tree-detail'),
        width: double.infinity,
        padding: EdgeInsets.all(t.space('x3')),
        decoration: BoxDecoration(
          color: t.color('panel'),
          borderRadius: BorderRadius.circular(t.radius('md')),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              '${n.title}: ${stateWord(n)}',
              style: TextStyle(
                color: t.color('text'),
                fontSize: t.type('body'),
              ),
            ),
            for (final l in lines) Line(l, dim: true, small: true),
            SizedBox(height: t.space('x2')),
            Wrap(
              spacing: t.space('x2'),
              runSpacing: t.space('x2'),
              children: [
                if (n.buyable && !choosing && n.prices.length == 1)
                  _armed == n.id
                      ? PanelButton(
                          'Confirm buy for ${n.prices.first.label}',
                          m.busy
                              ? null
                              : () {
                                  setState(() => _armed = '');
                                  m.buy(n.id);
                                },
                        )
                      : PanelButton(
                          'Buy',
                          m.busy ? null : () => setState(() => _armed = n.id),
                          semanticLabel:
                              'Buy ${n.title} for ${n.prices.first.label}',
                        ),
                if (n.buyable && !choosing && n.prices.length > 1)
                  PanelButton(
                    'Buy',
                    m.busy ? null : () => m.buy(n.id),
                    semanticLabel: 'Buy ${n.title}, choose how to pay',
                  ),
                if (choosing)
                  for (final p in n.prices)
                    PanelButton(
                      'Pay ${p.label}',
                      m.busy ? null : () => m.buy(n.id, currency: p.currency),
                      semanticLabel:
                          'Pay ${p.label}${p.scope.isEmpty ? '' : ' per ${p.scope}'} for ${n.title}',
                    ),
                if (_armed == n.id || choosing)
                  PanelButton(
                    'Cancel',
                    () => setState(() {
                      _armed = '';
                      m.clearChoice();
                    }),
                  ),
                if (n.switchable && !isCap)
                  PanelButton(
                    n.state == 'owned' ? 'Turn off' : 'Turn on',
                    m.busy
                        ? null
                        : () => m.switchNode(n.id, n.state != 'owned'),
                    semanticLabel:
                        '${n.state == 'owned' ? 'Turn off' : 'Turn on'} ${n.title}',
                  ),
              ],
            ),
            if (m.note.isNotEmpty) ...[
              SizedBox(height: t.space('x1')),
              Semantics(
                liveRegion: true,
                child: Text(
                  m.note,
                  style: TextStyle(
                    color: t.color('warn'),
                    fontSize: t.type('small'),
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }

  static String _span(int min) => min < 60
      ? '$min min'
      : min % 60 == 0
      ? '${min ~/ 60} h'
      : '${min ~/ 60} h ${min % 60} min';
}

class _Tab extends StatelessWidget {
  const _Tab(this.label, {required this.selected, required this.onTap});
  final String label;
  final bool selected;
  final VoidCallback onTap;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Semantics(
      button: true,
      selected: selected,
      label: '$label tab',
      excludeSemantics: true,
      onTap: onTap,
      child: GestureDetector(
        onTap: onTap,
        child: Container(
          padding: EdgeInsets.symmetric(
            horizontal: t.space('x3'),
            vertical: t.space('x1'),
          ),
          decoration: BoxDecoration(
            color: t.color(selected ? 'inset' : 'panel'),
            borderRadius: BorderRadius.circular(t.radius('sm')),
            border: Border.all(color: t.color(selected ? 'gold' : 'line')),
          ),
          child: Text(
            label,
            style: TextStyle(
              color: t.color(selected ? 'gold' : 'textDim'),
              fontSize: t.type('body'),
            ),
          ),
        ),
      ),
    );
  }
}

class _Canvas extends StatelessWidget {
  const _Canvas({
    required this.nodes,
    required this.selected,
    required this.onSelect,
  });
  final List<TreeNode> nodes;
  final String selected;
  final void Function(String id) onSelect;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final cells = layoutCells(nodes);
    var maxC = 0, maxR = 0;
    for (final c in cells.values) {
      if (c.$1 > maxC) maxC = c.$1;
      if (c.$2 > maxR) maxR = c.$2;
    }
    Offset origin(String id) {
      final c = cells[id]!;
      return Offset(c.$1 * _cellW, c.$2 * _cellH);
    }

    final edges = <(Offset, Offset)>[
      for (final n in nodes)
        for (final p in n.prereq)
          if (cells.containsKey(p))
            (
              origin(p) + const Offset(_nodeW, _nodeH / 2),
              origin(n.id) + const Offset(0, _nodeH / 2),
            ),
    ];
    return FocusTraversalGroup(
      child: Shortcuts(
        shortcuts: const {
          SingleActivator(LogicalKeyboardKey.arrowRight):
              DirectionalFocusIntent(TraversalDirection.right),
          SingleActivator(LogicalKeyboardKey.arrowLeft): DirectionalFocusIntent(
            TraversalDirection.left,
          ),
          SingleActivator(LogicalKeyboardKey.arrowUp): DirectionalFocusIntent(
            TraversalDirection.up,
          ),
          SingleActivator(LogicalKeyboardKey.arrowDown): DirectionalFocusIntent(
            TraversalDirection.down,
          ),
        },
        child: Actions(
          actions: {DirectionalFocusIntent: DirectionalFocusAction()},
          child: SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            child: SingleChildScrollView(
              child: SizedBox(
                width: (maxC + 1) * _cellW,
                height: (maxR + 1) * _cellH,
                child: Stack(
                  children: [
                    Positioned.fill(
                      child: CustomPaint(
                        painter: _Lines(edges, t.color('line')),
                      ),
                    ),
                    for (final n in nodes)
                      Positioned(
                        left: origin(n.id).dx,
                        top: origin(n.id).dy,
                        child: _NodeBox(
                          node: n,
                          selected: n.id == selected,
                          onTap: () => onSelect(n.id),
                        ),
                      ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _Lines extends CustomPainter {
  _Lines(this.edges, this.color);
  final List<(Offset, Offset)> edges;
  final Color color;
  @override
  void paint(Canvas canvas, Size size) {
    final p = Paint()
      ..color = color
      ..strokeWidth = 2
      ..style = PaintingStyle.stroke;
    for (final (a, b) in edges) {
      canvas.drawLine(a, b, p);
    }
  }

  @override
  bool shouldRepaint(_Lines o) =>
      o.color != color || o.edges.length != edges.length || !_same(o.edges);
  bool _same(List<(Offset, Offset)> o) {
    for (var i = 0; i < edges.length; i++) {
      if (o[i] != edges[i]) return false;
    }
    return true;
  }
}

class _NodeBox extends StatefulWidget {
  const _NodeBox({
    required this.node,
    required this.selected,
    required this.onTap,
  });
  final TreeNode node;
  final bool selected;
  final VoidCallback onTap;
  @override
  State<_NodeBox> createState() => _NodeBoxState();
}

class _NodeBoxState extends State<_NodeBox> {
  bool _focus = false;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final n = widget.node;
    final border = switch (n.state) {
      'available' => 'gold',
      'owned' => 'good',
      _ => 'line',
    };
    final dim = n.state == 'locked' || n.state == 'planned' || n.state == 'off';
    final price = n.prices.isEmpty ? '' : n.prices.first.label;
    final label =
        '${n.title}: ${stateWord(n)}${n.progress.isEmpty ? '' : ', have ${n.progress}'}${price.isEmpty ? '' : ', $price'}';
    return Semantics(
      button: true,
      selected: widget.selected,
      label: label,
      excludeSemantics: true,
      onTap: widget.onTap,
      child: FocusableActionDetector(
        onShowFocusHighlight: (v) => setState(() => _focus = v),
        shortcuts: const {
          SingleActivator(LogicalKeyboardKey.enter): ActivateIntent(),
          SingleActivator(LogicalKeyboardKey.space): ActivateIntent(),
        },
        actions: {
          ActivateIntent: CallbackAction<ActivateIntent>(
            onInvoke: (_) {
              widget.onTap();
              return null;
            },
          ),
        },
        child: GestureDetector(
          onTap: widget.onTap,
          child: Container(
            key: ValueKey('tree-node-${n.id}'),
            width: _nodeW,
            height: _nodeH,
            padding: EdgeInsets.all(t.space('x2')),
            decoration: BoxDecoration(
              color: t.color(widget.selected ? 'inset' : 'panel'),
              borderRadius: BorderRadius.circular(t.radius('md')),
              border: Border.all(
                color: t.color(_focus ? 'focus' : border),
                width: _focus || widget.selected ? 2 : 1,
              ),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  n.title,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    color: t.color(dim ? 'textDim' : 'text'),
                    fontSize: t.type('small'),
                  ),
                ),
                Text(
                  stateWord(n),
                  style: TextStyle(
                    color: t.color(
                      n.state == 'available'
                          ? 'gold'
                          : n.state == 'owned'
                          ? 'good'
                          : 'textMute',
                    ),
                    fontSize: t.type('small'),
                  ),
                ),
                if (price.isNotEmpty && n.state != 'owned' && n.state != 'off')
                  Text(
                    price,
                    style: TextStyle(
                      color: t.color('textMute'),
                      fontSize: t.type('small'),
                    ),
                  ),
                if (n.progress.isNotEmpty && n.state == 'locked')
                  Text(
                    n.progress,
                    style: TextStyle(
                      color: t.color('textMute'),
                      fontSize: t.type('small'),
                    ),
                  ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
