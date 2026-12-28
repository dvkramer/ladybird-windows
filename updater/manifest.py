import hashlib, json, pathlib, re, sys
v, path = sys.argv[1:]
p = pathlib.Path(path)
if not re.fullmatch(r'\d{4}\.\d{1,2}\.\d{1,4}', v): raise SystemExit('Invalid version')
if p.name != f'ladybird-{v}-windows-x86_64-unofficial.zip': raise SystemExit('Unexpected filename')
with p.open('rb') as f: digest=hashlib.file_digest(f,'sha256').hexdigest()
print(json.dumps(dict(schema='1',repo='dvkramer/ladybird-windows',arch='x86_64',version=v,asset=p.name,sha256=digest),separators=(',',':'),sort_keys=True))
