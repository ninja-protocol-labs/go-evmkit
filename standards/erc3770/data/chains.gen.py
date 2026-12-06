# Regenerates chains.json.gz from github.com/ethereum-lists/chains: python3 chains.gen.py <checkout>/_data/chains
import glob, gzip, json, os, sys

rows = sorted((c["chainId"], c["shortName"]) for c in (json.load(open(f)) for f in glob.glob(os.path.join(sys.argv[1], "*.json"))))
with gzip.GzipFile(os.path.join(os.path.dirname(os.path.abspath(__file__)), "chains.json.gz"), "wb", 9, mtime=0) as out:
    out.write(json.dumps({name: chain_id for chain_id, name in rows}, separators=(",", ":")).encode())
