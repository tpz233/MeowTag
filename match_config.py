"""Persistent matching preferences behind the small settings window."""
from pathlib import Path
import json
from sources import sources, choices

DEFAULT_SOURCE = '网易云音乐'
CATEGORIES = ('t', 'l', 'c')


def default_config():
    all_sources = list(sources)
    values = {k: DEFAULT_SOURCE for k in CATEGORIES}
    return {'match': values.copy(), 'quick': values.copy(), 'enabled': all_sources}


def load(path):
    cfg = default_config()
    try:
        raw = json.loads(Path(path).read_text('utf8'))
    except (OSError, ValueError, TypeError):
        return cfg
    # Earlier versions stored the last temporary search, not explicit defaults.
    if isinstance(raw, dict) and 'match' not in raw:
        return cfg
    for group in ('match', 'quick'):
        values = raw.get(group, {}) if isinstance(raw, dict) else {}
        if isinstance(values, dict):
            for key in CATEGORIES:
                value = values.get(key)
                if value in ['不匹配','全部']+choices(key):
                    cfg[group][key] = value
    enabled = raw.get('enabled') if isinstance(raw, dict) else None
    if isinstance(enabled, list):
        cfg['enabled'] = [x for x in enabled if x in sources]
    return cfg


def save(path, cfg):
    path = Path(path)
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(cfg, ensure_ascii=False, indent=2), 'utf8')
