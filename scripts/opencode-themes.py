"""Extract opencode themes from the compiled opencode binary and convert them to ttt theme JSON."""
import json, os, re, sys

BIN = r'C:\Users\lzhl\AppData\Roaming\npm\node_modules\@opencode\cli\bin\opencode.exe'

raw = open(BIN, 'rb').read()

# ---------------------------------------------------------------- JS parsing
class P:
    def __init__(self, s, i=0):
        self.s, self.i = s, i

    def ws(self):
        while self.i < len(self.s) and self.s[self.i] in ' \t\n\r':
            self.i += 1

    def value(self):
        self.ws()
        c = self.s[self.i]
        if c == '{':
            return self.obj()
        if c == '[':
            return self.arr()
        if c == '"':
            return self.string()
        # literal
        j = self.i
        while self.i < len(self.s) and self.s[self.i] not in ',}]':
            self.i += 1
        lit = self.s[j:self.i].strip()
        if lit == 'true': return True
        if lit == 'false': return False
        if lit == 'null': return None
        return lit

    def string(self):
        self.i += 1
        out = []
        while True:
            c = self.s[self.i]
            if c == '\\':
                out.append(self.s[self.i:self.i+2]); self.i += 2; continue
            if c == '"':
                self.i += 1; break
            out.append(c); self.i += 1
        return json.loads('"' + ''.join(out) + '"')

    def key(self):
        self.ws()
        if self.s[self.i] == '[':          # ["one-dark"]
            self.i += 1
            k = self.string()
            assert self.s[self.i] == ']'
            self.i += 1
            return k
        if self.s[self.i] == '"':
            return self.string()
        j = self.i
        while self.s[self.i] not in ':':
            self.i += 1
        return self.s[j:self.i].strip()

    def obj(self):
        self.i += 1
        out = {}
        while True:
            self.ws()
            if self.s[self.i] == '}':
                self.i += 1
                return out
            k = self.key()
            self.ws()
            assert self.s[self.i] == ':', (k, self.s[self.i:self.i+30])
            self.i += 1
            out[k] = self.value()
            self.ws()
            if self.s[self.i] == ',':
                self.i += 1

    def arr(self):
        self.i += 1
        out = []
        while True:
            self.ws()
            if self.s[self.i] == ']':
                self.i += 1
                return out
            out.append(self.value())
            self.ws()
            if self.s[self.i] == ',':
                self.i += 1


def extract_block(text, start):
    """start points at 'var X={'; return the object substring."""
    i = text.index('{', start)
    depth, j, n = 0, i, len(text)
    instr = False
    while j < n:
        c = text[j]
        if instr:
            if c == '\\': j += 2; continue
            if c == '"': instr = False
        else:
            if c == '"': instr = True
            elif c == '{': depth += 1
            elif c == '}':
                depth -= 1
                if depth == 0:
                    return text[i:j+1]
        j += 1
    raise ValueError('unbalanced')


# ---------------------------------------------------------------- find themes
text = raw.decode('utf-8', 'ignore')

# name -> var map
m = re.search(r'var Ne=\{([^{}]*)\};', text)
name_var = {}
for m2 in re.finditer(r'(?:\["([^"]+)"\]|([A-Za-z_$][\w$]*)):([A-Za-z_$][\w$]*)', m.group(1)):
    k, bare, var = m2.group(1), m2.group(2), m2.group(3)
    name_var[k or bare] = var
var_name = {v: k for k, v in name_var.items()}

themes = {}
EXTRA = {'Jr': 'opencode', '_r': 'opencode-alt'}
for mt in re.finditer(r'var ([A-Za-z_$][\w$]*)=\{\$schema:"https://opencode\.ai/theme\.json"', text):
    var = mt.group(1)
    if var not in var_name and var not in EXTRA:
        continue
    blob = extract_block(text, mt.start())
    themes[var_name.get(var) or EXTRA[var]] = P(blob).value()

# ---------------------------------------------------------------- resolution
def walk(ctx, path):
    cur = ctx
    hops = 0
    for i, part in enumerate(path):
        while isinstance(cur, str) and cur.startswith('$') and hops < 8:
            hops += 1
            cur = walk(ctx, cur[1:].split('.'))
        if isinstance(cur, dict) and part in cur:
            cur = cur[part]
        else:
            return None
    while isinstance(cur, str) and cur.startswith('$') and hops < 8:
        hops += 1
        cur = walk(ctx, cur[1:].split('.'))
    return cur


def resolve(v, ctx, depth=0):
    if depth > 6:
        return None
    if isinstance(v, str):
        if v.startswith('$'):
            got = walk(ctx, v[1:].split('.'))
            return resolve(got, ctx, depth+1) if got is not None else None
        if v.startswith('#') and (len(v) in (7, 9)):
            return v
        return None
    if isinstance(v, dict):
        return {k: resolve(x, ctx, depth+1) for k, x in v.items()}
    return None


def flatten(d, prefix=''):
    out = {}
    for k, v in (d or {}).items():
        key = f'{prefix}.{k}' if prefix else k
        if isinstance(v, dict) and not ('dark' in v and 'light' in v):
            out.update(flatten(v, key))
        else:
            out[key] = v
    return out


def mode_tokens(theme, mode):
    if 'base' in theme:                       # v2 format
        ctx = {'base': theme['base']}
        ctx.update({k: v for k, v in theme.items() if k not in ('base', 'dark', 'light')})
        mm = theme.get(mode) or {}
        ctx.update({k: v for k, v in mm.items() if k != 'hue'})
        ctx['hue'] = mm.get('hue', {})
        flat = {}
        flat.update(flatten(theme['base']))
        flat.update(flatten({k: v for k, v in mm.items() if k != 'hue'}))
        return {k: resolve(v, ctx) for k, v in flat.items()}
    # v1 format
    inner = theme.get('theme') if isinstance(theme.get('theme'), dict) else theme
    flat = flatten(inner)
    tokens = {}
    for k, v in flat.items():
        if isinstance(v, dict) and 'dark' in v:
            tokens[k] = v.get(mode)
        else:
            tokens[k] = v
    defs = theme.get('defs', {}) or {}
    out = {}
    for k, v in tokens.items():
        if isinstance(v, str):
            if v in defs:
                out[k] = defs[v]
            elif v.startswith('#'):
                out[k] = v
            else:
                out[k] = None
        else:
            out[k] = None
    return out


def normalize(tok):
    """Map v2 dotted tokens (text.base, diff.background.added, ...) onto the
    flat names the converter uses for v1 themes."""
    def g(*paths):
        for p in paths:
            v = tok.get(p)
            if isinstance(v, str) and v.startswith('#'):
                return v
        return None

    out = dict(tok)
    pairs = {
        'text': ('text.base',),
        'textMuted': ('text.muted',),
        'background': ('background.base',),
        'backgroundPanel': ('background.raised.base', 'background.raised.high'),
        'backgroundElement': ('background.raised.high', 'background.raised.max'),
        'primary': ('text.action.primary.base', 'syntax.function'),
        'accent': ('syntax.function',),
        'secondary': ('syntax.keyword',),
        'error': ('text.feedback.error.base',),
        'warning': ('text.feedback.warning.base',),
        'success': ('text.feedback.success.base',),
        'info': ('text.feedback.info.base',),
        'border': ('border.base',),
        'borderActive': ('border.base',),
        'diffAdded': ('diff.text.added',),
        'diffRemoved': ('diff.text.removed',),
        'diffContext': ('diff.text.context',),
        'diffAddedBg': ('diff.background.added',),
        'diffRemovedBg': ('diff.background.removed',),
        'diffContextBg': ('diff.background.context',),
        'diffLineNumber': ('diff.lineNumber.text',),
        'syntaxComment': ('syntax.comment',),
        'syntaxKeyword': ('syntax.keyword',),
        'syntaxFunction': ('syntax.function',),
        'syntaxVariable': ('syntax.variable',),
        'syntaxString': ('syntax.string',),
        'syntaxNumber': ('syntax.number',),
        'syntaxType': ('syntax.type',),
        'syntaxOperator': ('syntax.operator',),
        'syntaxPunctuation': ('syntax.punctuation',),
    }
    for dst, paths in pairs.items():
        if out.get(dst) is None:
            v = g(*paths)
            if v:
                out[dst] = v
    return out


# ---------------------------------------------------------------- ttt mapping
def t(tok, key, default=None):
    v = hx(tok.get(key))
    return v if v else default


def hx(v):
    """Normalize #rgb / #rrggbb / #rrggbbaa to #rrggbb."""
    if not isinstance(v, str) or not v.startswith('#'):
        return None
    v = v.upper()[1:]
    if len(v) == 3:
        v = ''.join(c * 2 for c in v)
    elif len(v) == 4:
        v = ''.join(c * 2 for c in v)
    elif len(v) == 8:
        v = v[:6]
    if len(v) != 6:
        return None
    try:
        int(v, 16)
    except ValueError:
        return None
    return '#' + v


def mix(a, b, f):
    a, b = (hx(a) or '#000000').lstrip('#'), (hx(b) or '#000000').lstrip('#')
    ca = [int(a[i:i+2], 16) for i in (0, 2, 4)]
    cb = [int(b[i:i+2], 16) for i in (0, 2, 4)]
    return '#' + ''.join(f'{round(x+(y-x)*f):02x}' for x, y in zip(ca, cb))


def build(name, tok):
    text_c = t(tok, 'text', '#eeeeee')
    muted = t(tok, 'textMuted', mix(text_c, t(tok, 'background', '#000000'), 0.5))
    bg = t(tok, 'background', '#000000')
    bg_panel = t(tok, 'backgroundPanel', mix(bg, text_c, 0.08))
    bg_elem = t(tok, 'backgroundElement', mix(bg, text_c, 0.14))
    primary = t(tok, 'primary', tok.get('accent') or text_c)
    accent = t(tok, 'accent', primary)
    secondary = t(tok, 'secondary', accent)
    err = t(tok, 'error', '#e06c75')
    warn = t(tok, 'warning', '#e5c07b')
    ok = t(tok, 'success', '#7fd88f')
    info = t(tok, 'info', '#56b6c2')
    border = t(tok, 'border', mix(bg, text_c, 0.25))
    border_act = t(tok, 'borderActive', mix(bg, text_c, 0.5))
    d_add = t(tok, 'diffAddedBg', mix(bg, ok, 0.18))
    d_del = t(tok, 'diffRemovedBg', mix(bg, err, 0.18))
    d_ctx = t(tok, 'diffContextBg', bg_panel)
    sel_bg = mix(bg, primary, 0.28)
    ln = t(tok, 'diffLineNumber', muted)

    syn = lambda k, d: t(tok, 'syntax' + k, d)
    theme = {
        "default": {"fg": text_c, "bg": bg},
        "muted": {"fg": muted},
        "success": {"fg": ok},
        "danger": {"fg": err},
        "warning": {"fg": warn},
        "border": {"fg": border},
        "borderActive": {"fg": border_act},
        "statusBar": {"fg": muted, "bg": bg_panel},
        "commitHeader": {"fg": accent, "bold": True},
        "tabs": {
            "active": {"fg": primary, "bg": bg_panel, "bold": True},
            "inactive": {"fg": muted, "bg": bg_panel},
        },
        "sidebar": {
            "header": {"fg": text_c, "bg": bg_panel, "bold": True},
            "item": {"fg": text_c, "bg": bg_panel},
            "selected": {"fg": primary, "bg": bg_elem, "bold": True},
        },
        "dialog": {
            "input": {"fg": text_c, "bg": bg_elem},
            "item": {"fg": text_c, "bg": bg_panel},
            "selected": {"fg": primary, "bg": bg_elem, "bold": True},
            "muted": {"fg": muted, "bg": bg_panel},
        },
        "editor": {
            "lineNumber": {"fg": ln},
            "activeLine": {"bg": mix(bg, text_c, 0.06)},
            "selection": {"bg": sel_bg},
            "searchMatch": {"fg": bg, "bg": warn},
            "searchActive": {"fg": bg, "bg": accent},
            "bracketMatch": {"bg": bg_elem},
            "diagnostics": {
                "error": {"fg": err}, "warning": {"fg": warn},
                "info": {"fg": info}, "hint": {"fg": muted},
            },
        },
        "menu": {
            "item": {"fg": text_c, "bg": bg_panel},
            "active": {"fg": primary, "bg": bg_elem, "bold": True},
        },
        "hover": {"bold": {"fg": text_c, "bold": True}, "code": {"fg": accent, "bg": bg_elem}},
        "diff": {"added": {"bg": d_add}, "deleted": {"bg": d_del}, "modified": {"bg": d_ctx}},
        "scrollbar": {"fg": border_act, "bg": bg_panel},
        "syntax": {
            "comment": {"fg": syn('Comment', muted)},
            "string": {"fg": syn('String', ok)},
            "keyword": {"fg": syn('Keyword', secondary), "bold": True},
            "number": {"fg": syn('Number', warn)},
            "operator": {"fg": syn('Operator', info)},
            "function": {"fg": syn('Function', primary)},
            "type": {"fg": syn('Type', accent)},
            "builtin": {"fg": syn('Type', accent)},
            "variable": {"fg": syn('Variable', err)},
            "punctuation": {"fg": syn('Punctuation', text_c)},
            "tag": {"fg": syn('Keyword', secondary), "bold": True},
            "attribute": {"fg": syn('Type', accent)},
        },
        "terminal": {
            # No terminal.background: bundled themes keep terminal transparency.
            "foreground": text_c,
            "black": bg_elem, "red": err, "green": ok, "yellow": warn,
            "blue": primary, "magenta": secondary, "cyan": info, "white": text_c,
            "brightBlack": muted, "brightRed": mix(err, '#ffffff', 0.3),
            "brightGreen": mix(ok, '#ffffff', 0.3), "brightYellow": mix(warn, '#ffffff', 0.3),
            "brightBlue": mix(primary, '#ffffff', 0.35), "brightMagenta": mix(secondary, '#ffffff', 0.3),
            "brightCyan": mix(info, '#ffffff', 0.3), "brightWhite": mix(text_c, '#ffffff', 0.4),
        },
        "borders": {
            "horizontal": "─", "vertical": "│", "topLeft": "┌", "topRight": "┐",
            "bottomLeft": "└", "bottomRight": "┘", "topTee": "┬", "bottomTee": "┴",
            "leftTee": "├", "rightTee": "┤",
        },
    }
    return theme


def clean(obj):
    if isinstance(obj, dict):
        return {k: clean(v) for k, v in obj.items() if v not in (None, {})}
    return obj


if __name__ == '__main__':
    outdir = sys.argv[1]
    os.makedirs(outdir, exist_ok=True)
    written = []
    for name in sorted(themes):
        th = themes[name]
        modes = ['dark']
        if 'base' in th:
            modes = ['dark', 'light']
        elif any(isinstance(v, dict) and 'light' in v for v in flatten(th).values()):
            modes = ['dark', 'light']
        for mode in modes:
            tok = normalize(mode_tokens(th, mode))
            theme = clean(build(name, tok))
            fname = f'oc-{name}' + ('' if mode == 'dark' else '-light') + '.json'
            with open(os.path.join(outdir, fname), 'w', encoding='utf-8') as f:
                json.dump(theme, f, indent=2, ensure_ascii=False)
                f.write('\n')
            written.append(fname)
    print(f'{len(written)} themes written to {outdir}')
    print(', '.join(written))
