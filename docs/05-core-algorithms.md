# 05 · Core Matching Algorithm — Blue Lost & Found

Implemented in `backend/matching.go`:
1. **Canonical Colour Normalization:** Maps `navy`, `royal`, `teal`, `sky`, `cobalt` -> `blue`; `grey`, `charcoal`, `silver` -> `gray`, etc.
2. **Item Synonym Normalization:** Maps `water bottle`, `flask`, `tumbler`, `sipper` -> `bottle`; `hoodie`, `sweatshirt`, `pullover` -> `hoodie`; `airpods`, `earphones`, `headphones` -> `earbuds`.
3. **Weighted Scoring (0–99):**
   - Item category match: `+45` (substring `+35`)
   - Exact colour `+25` / colour-family match `+22`
   - Exact hotspot `+18` / nearby `+12`
   - Brand match `+12`
   - Description token overlap: up to `+12`
4. Returns top 8 opposite-type (`lost` <-> `found`) open reports with `score >= 30`.
