"""Build internal/api/static/provinces.json from geoBoundaries Thailand ADM1.

Source: geoBoundaries gbOpen THA ADM1 (OpenStreetMap contributors, ODbL 1.0)
https://www.geoboundaries.org/api/current/gbOpen/THA/ADM1/

    python3 scripts/build_provinces.py data/vendor/tha-adm1.geojson internal/api/static/provinces.json

Rings are simplified with Douglas-Peucker and rounded to 4 decimals (about 11 m),
islands below a minimum area are dropped, so the map loads fast.
"""
import json
import sys

TOLERANCE = 0.004  # degrees, about 400 m
MIN_AREA = 0.0004  # square degrees; drops tiny islands


def perp(p, a, b):
    (x, y), (x1, y1), (x2, y2) = p, a, b
    dx, dy = x2 - x1, y2 - y1
    if dx == 0 and dy == 0:
        return ((x - x1) ** 2 + (y - y1) ** 2) ** 0.5
    t = max(0, min(1, ((x - x1) * dx + (y - y1) * dy) / (dx * dx + dy * dy)))
    return ((x - x1 - t * dx) ** 2 + (y - y1 - t * dy) ** 2) ** 0.5


def simplify(points, tol):
    if len(points) < 3:
        return points
    keep = [False] * len(points)
    keep[0] = keep[-1] = True
    stack = [(0, len(points) - 1)]
    while stack:
        s, e = stack.pop()
        best, idx = 0.0, -1
        for i in range(s + 1, e):
            d = perp(points[i], points[s], points[e])
            if d > best:
                best, idx = d, i
        if best > tol and idx > 0:
            keep[idx] = True
            stack += [(s, idx), (idx, e)]
    return [p for p, k in zip(points, keep) if k]


def area(ring):
    return abs(sum(x1 * y2 - x2 * y1 for (x1, y1), (x2, y2) in zip(ring, ring[1:] + ring[:1]))) / 2


def main(src, dst):
    data = json.load(open(src, encoding="utf-8"))
    out, kept = [], 0
    for f in data["features"]:
        g = f["geometry"]
        polys = g["coordinates"] if g["type"] == "MultiPolygon" else [g["coordinates"]]
        shapes = []
        for poly in polys:
            outer = simplify([tuple(p[:2]) for p in poly[0]], TOLERANCE)
            if len(outer) < 4 or area(outer) < MIN_AREA:
                continue
            rings = [outer] + [r for r in (simplify([tuple(p[:2]) for p in h], TOLERANCE) for h in poly[1:]) if len(r) >= 4 and area(r) >= MIN_AREA]
            shapes.append([[[round(x, 4), round(y, 4)] for x, y in r] for r in rings])
            kept += sum(len(r) for r in rings)
        name = f["properties"]["shapeName"].replace(" Province", "")
        out.append({"name": name, "iso": f["properties"]["shapeISO"], "polygons": shapes})
    out.sort(key=lambda p: p["iso"])
    json.dump({"source": "geoBoundaries gbOpen THA ADM1, OpenStreetMap contributors, ODbL 1.0", "provinces": out},
              open(dst, "w", encoding="utf-8"), ensure_ascii=False, separators=(",", ":"))
    print(f"{len(out)} provinces, {kept} points")


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
