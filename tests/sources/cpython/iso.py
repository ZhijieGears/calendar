import json, sys, datetime, platform
def off(td):
    n = int(td.total_seconds()); sign = '-' if n < 0 else '+'; n = abs(n)
    return '%s%02d:%02d' % (sign, n // 3600, n // 60 % 60) + (':%02d' % (n % 60) if n % 60 else '')
cases = json.load(open(sys.argv[1]))['cases']
vecs = []
for c in cases:
    if c['params'].get('formats') != ['iso8601']:
        continue
    v = {'value': c['value']}
    s = c['value']
    try:
        if s.lstrip().upper().startswith('T') or (len(s) > 2 and s[2] == ':'):
            t = datetime.time.fromisoformat(s)
            v['time'] = t.isoformat()
            if t.utcoffset() is not None: v['offset'] = off(t.utcoffset())
        else:
            d = datetime.datetime.fromisoformat(s)
            v['date'] = d.date().isoformat()
            if any(ch in s for ch in 'Tt ') and len(s.strip()) > 10 or 'T' in s:
                v['time'] = d.time().isoformat()
            if d.utcoffset() is not None: v['offset'] = off(d.utcoffset())
    except Exception as e:
        v['error'] = type(e).__name__
    vecs.append(v)
out = {'reference': {'name': 'CPython datetime', 'version': platform.python_version(), 'runtime': 'CPython ' + platform.python_version(), 'settings': 'datetime.datetime.fromisoformat (datetime.time.fromisoformat for a time alone) on every case of tests/cases/parse-date-text.json whose only format is iso8601, in its order: the date, time (isoformat) and UTC offset it reads, or the error'}, 'vectors': vecs}
with open(sys.argv[2], 'w') as fh:
    fh.write('{\n "reference": ' + json.dumps(out['reference']) + ',\n "vectors": [\n' + ',\n'.join('  ' + json.dumps(x, ensure_ascii=False) for x in vecs) + '\n ]\n}\n')
