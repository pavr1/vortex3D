# Vortex 3D — Price proposal (2026-12-24)

Status: proposal approved by Pablo on 2026-12-24 ("usar los precios recomendados"). Applied on branch `daily/2026-12-24` to `sources/catalogo.json` (panel prices) and to the Seller seed; nothing committed until he approves the branch (rules.md rule 8).

## Rule
Margin must be at least 30% of the FINAL sale price: price = cost / 0.7 (cost 100 -> price ~143, profit ~43 = 30% of 143). Not cost x 1.3.

## Cost assumptions (items marked "Pablo" are his data; "assumption" must be confirmed)
- Filament: ₡15,000/kg = ₡15/g (assumption). Print speed of material: 11 g per print hour, from profile tests in CLAUDE.md (assumption).
- Electricity: ₡100/kWh (assumption; Pablo pays ~₡25,000/month for the whole house) x 0.25 kW K2 Pro = ₡25 per print hour (assumption).
- LED ₡1,400 (Pablo: ₡1,300-1,500) and lamp shade ("plafón") ₡1,400 (Pablo: "similar").
- Switch cable ₡2,500 (Pablo, from memory; invoice to be shown).
- Shipping: ₡4,000 worst case, always (Pablo; GAM is about ₡3,500). Free for the customer.
- Bubble wrap: Temu roll 60x250 cm = 1.5 m² at ₡2,214 (Pablo) = ₡1,476/m². Wrap per size 0.12 / 0.18 / 0.30 / 0.55 m² (assumption).
- Box: ₡800 / ₡1,200 / ₡1,800 / ₡3,000 per size (assumption, NOT quoted; Pablo has no boxes yet).
- Not included: failed prints (0% assumed), Pablo's own time, printer depreciation, SINPE fees, keychains (no LED/shade/cable; calculate separately).
- Print hours per size from `catalogo.json`: 4 / 6 / 10 / 17 h.

## Final table
| Size | Total cost | Suggested price | Profit | % of price | Current agreed price |
|---|---|---|---|---|---|
| S 10 cm | ₡11,040 | **₡15,900** | ₡4,860 | 30.6% | ₡8,500 (loses ₡2,540) |
| M 15 cm | ₡11,910 | **₡17,000** | ₡5,090 | 30.0% | ₡13,500 (12%) |
| L 20 cm | ₡13,440 | **₡19,500** | ₡6,060 | 31.1% | ₡23,500 (43%) |
| XL 30 cm | ₡16,340 | **₡23,500** | ₡7,160 | 30.5% | ₡45,000 (64%) |

Notes: current L and XL prices leave room either to lower prices and compete or to keep them for more profit; S and M must go up. The `catalogo.json` panel prices (10x10 ₡14,500, 15x10 ₡18,500, 20x15 ₡24,500, 30x20 ₡36,000) reach 30% only at 15x10 and above (10x10 gives ~24%).

## Next steps
1. Quote boxes per size and replace the box assumption.
2. Confirm filament price/gram usage per piece (read grams from Creality Print), electricity rate, failure rate.
3. Calculate keychain prices separately.
4. After Pablo's explicit approval: update `sources/catalogo.json` on the daily branch and follow rules.md rule 8.

## Keychains (6 cm) and the free-shipping threshold (added 2026-12-24)
Shipping rule (Pablo): free for the customer from ₡8,000 of order; below that the customer pays shipping. When shipping is free, Vortex 3D absorbs it (₡4,000 worst case) and it counts as cost.

Keychain unit cost, ALL assumptions to confirm: ~8 g of filament (₡15/g = ₡120), ~2 h of printing (₡25/h = ₡50), keyring/hardware ₡150, packaging ₡130 -> about ₡450 per keychain. No LED, shade or cable. Real grams and time must come from Creality Print with the "Llaveros HD Pro" profile.

Current prices: 1 = ₡3,000; 2-3 = ₡2,500 each; 4+ = ₡2,000 each.

| Order | Revenue | Item cost | Shipping absorbed | Profit % (threshold ₡8,000) | Profit % (threshold ₡10,000) |
|---|---|---|---|---|---|
| 1 keychain | ₡3,000 | ₡450 | customer pays | 85% | 85% |
| 2 keychains | ₡5,000 | ₡900 | customer pays | 82% | 82% |
| 3 keychains | ₡7,500 | ₡1,350 | customer pays | 82% | 82% |
| 4 keychains | ₡8,000 | ₡1,800 | ₡4,000 | **27.5%** | 77% (customer pays) |
| 5 keychains | ₡10,000 | ₡2,250 | ₡4,000 | 37.5% | 37.5% |
| 8 keychains | ₡16,000 | ₡3,600 | ₡4,000 | 52.5% | 52.5% |

Findings:
- Keychain prices themselves are well above the 30% margin; shipping is the only problem.
- With a ₡8,000 threshold, an order of exactly 4 keychains falls to 27.5% (below 30%). The break-even order with ₡4,000 shipping is 5 keychains (₡10,000).
- Recommendation: raise the free-shipping threshold from ₡8,000 to ₡10,000 (or keep ₡8,000 and accept 27.5% on 4-keychain orders). Lamps (₡15,900 or more) are always above any threshold, so their free shipping is already counted in their cost. Needs Pablo's approval.

## Decision (Pablo, 2026-12-24)
Free shipping threshold raised from ₡8,000 to **₡10,000**. Keychain prices stay as they are (1 = ₡3,000; 2-3 = ₡2,500 each; 4+ = ₡2,000 each). Not yet applied to `catalogo.json`, the flyers (`apps/Vortex3D-precios*.jpg`, which say ₡8,000) or the Seller app; those changes need his explicit approval and the branch workflow (rules.md rule 8).

## Lithophane lamp boxes: 2 vs 4 lithophanes (Finance, 2026-12-25)
Replaces the "panel with photo" sizes (10x10 / 15x10 / 20x15 / 30x20). Pablo (2026-12-25): the lithophane is 15x10 (horizontal) or 10x15 (vertical), same size; the options are 2 or 4 lithophanes in boxes 9 cm deep. 30x20 does not exist. The 4/6/10/17 h of the previous table were invented and are no longer used. Same rule: price = cost / 0.7 (margin >= 30% of the final price).

### Print data (what is measured and what is not)
- MEASURED (Pablo's 2026-12-07 cube print): 4 walls 138x140x3 in one tray = 16 h 48 min, 161 g, i.e. ~4.2 h and ~40 g per lithophane panel. Used for each 15x10 panel (conservative: a 150x100 panel is smaller, ~3.3 h / 31 g).
- MEASURED on the STLs (Kit Litofanias 9cmDepth v2, solid volumes): 15x10 box 153.4 cm3, lid 48.6 cm3, 55x55 porcelain holder 11.0 cm3, 4-face lamp body 116.8 cm3, lamp base 93.6 cm3.
- ASSUMED: effective fill (walls + 10-15% infill) 55% box, 80% lid, 50% lamp body/base, 70% holder; PLA 1.24 g/cm3; ~8-10 g/h for non-lithophane parts. NOTHING of the box/lamp set has been printed yet: real grams and hours must come from Creality Print.
- Filament ₡15/g, electricity ₡25 per print hour, +10% failure allowance on material and energy (all assumptions, same as the table above).

### Cost and price
| Item | 2 lithophanes | 4 lithophanes |
|---|---|---|
| Estimated filament | ~243 g (2 panels 80 + box 105 + lid 48 + holder 10) | ~300 g (4 panels 160 + body 72 + base 58 + holder 10) |
| Estimated print time | ~25 h | ~31 h |
| Filament + energy + 10% failures | ₡4,700 | ₡5,800 |
| LED ₡1,400 + shade/socket ₡1,400 + switch cable ₡2,500 | ₡5,300 | ₡5,300 |
| Shipping box (ASSUMED, not quoted) + bubble wrap + silicone | ₡2,443 (box ₡1,800) | ₡2,990 (box ₡2,200) |
| Shipping absorbed (worst case) | ₡4,000 | ₡4,000 |
| **Total cost** | **₡16,443** | **₡18,090** |
| **Price at 30% margin** | **₡23,500** (profit ₡7,057 = 30.0%) | **₡26,000** (profit ₡7,910 = 30.4%) |

### Market comparison (no Costa Rica price was found online)
- Colombia, 3d-land.co: lithophane lamp 60,000 COP on sale (~₡7,500, single face, size not stated).
- Spain, cosasoriginales.com: lithophane lamp 21x16x15 cm with 4 W LED, 45.90 EUR (~₡27,000 with VAT).
So ₡23,500 / ₡26,000 sits at the high end of the range, with free shipping included. The 4-face option is only ₡2,500 more than the 2-face one, which makes it the better deal for the customer; adding a face costs ~₡1,650.

### To confirm with Pablo
1. What the 2-lithophane product is exactly (assumed: 15x10 box with lid and 2 panels). 2. Real box quotes. 3. Real grams/hours from Creality Print. 4. Whether the old 10x10/15x10/20x15/30x20 plates are dropped (applied that way in `sources/catalogo.json`).
Not committed; waits for Pablo's approval (rules.md rule 8).


## Lithophane menu: 6 prices by size (Finance, 2026-12-25)
Source: Pablo's menu (generator-based). Each option is horizontal or vertical, same price. Same method and assumptions as the 2026-12-25 section above (price = cost / 0.7, margin >= 30% of final price, free shipping absorbed at ₡4,000, ₡15/g, ₡25/h, +10% failures, LED 1,400 + shade 1,400 + cable 2,500).
Scaling (ASSUMED): panel filament 40 g / 4.2 h for P (measured basis), scaled by panel area: M x1.56 (62 g, 6.6 h), L x2.0 (80 g, 8.4 h). 2-face box/lid volumes measured on the STLs (box/lid cm3: P 153/49, M 188/61, L 211/69). 4-face lamp P measured (body 117, base 94 cm3); M and L 4-face have NO STL: body/base scaled by wall area and footprint (M body 174, base 148; L body 217, base 192 cm3). Effective fill: box 55%, lid 80%, body/base 50%. Shipping box + wrap + silicone assumed, not quoted.

| Option | Filament | Hours | Filament+energy+10% | LED/shade/cable | Packaging | Shipping | Total cost | Price (>=30%) |
|---|---|---|---|---|---|---|---|---|
| P 10x15 · 2 lit · 9 cm | ~243 g | ~25 | ₡4,700 | ₡5,300 | ₡2,443 | ₡4,000 | ₡16,443 | **₡23,500** |
| P 10x15 · 4 lit · 10 cm | ~300 g | ~31 | ₡5,800 | ₡5,300 | ₡2,990 | ₡4,000 | ₡18,090 | **₡26,000** |
| M 13x18 · 2 lit · 9 cm | ~322 g | ~34 | ₡5,850 | ₡5,300 | ₡3,090 | ₡4,000 | ₡18,240 | **₡26,500** |
| M 13x18 · 4 lit · 13 cm | ~457 g | ~46 | ₡8,800 | ₡5,300 | ₡4,233 | ₡4,000 | ₡22,333 | **₡32,000** |
| L 15x20 · 2 lit · 9 cm | ~382 g | ~41 | ₡7,430 | ₡5,300 | ₡3,738 | ₡4,000 | ₡20,468 | **₡29,500** |
| L 15x20 · 4 lit · 15 cm | ~583 g | ~58 | ₡11,200 | ₡5,300 | ₡5,328 | ₡4,000 | ₡25,828 | **₡37,000** |

Caveats: nothing of the box/lamp sets has been printed; real grams/hours must come from Creality Print. The 4-lit P keeps the 9 cm depth cost although the menu says 10 cm. Large lamps may cost more than ₡4,000 to ship (verify with Correos). Not committed; waits for Pablo's approval (rules.md rule 8).


## Lithophane prices by shape, size and faces (Finance, 2026-12-25)
Method (ASSUMED, nothing printed): for each shape the variable cost (filament + energy + 10% failures + packaging) of the rectangular plate is interpolated by effective area = bounding box area x shape fill (circle/oval 0.785, heart 0.75, arch 0.89, hexagon 0.87, others 1.0), using the P/M/L rectangle points of the previous section (150/234/300 cm2). Curved plate and themed frames: x1.10 variable cost (extra material). Fixed: LED/shade/cable ₡5,300 and shipping ₡4,000 absorbed. Price = cost / 0.7 (margin >= 30%), rounded UP to ₡500. Only the P rectangular 2-face and 4-face lamp have STL measurements; every other 4-face body/base is scaled. Kit sizes (P/M/L, cm): rectangle 10x15/13x18/15x20; square 10x10/13x13/15x15; heart 10/13/16; oval 10x13/13x18/15x20; circle d10/13/16; arch 10x13/13x18/15x20; hexagon 10/13/16.

| Shape | P 2 faces | P 4 faces | M 2 faces | M 4 faces | L 2 faces | L 4 faces |
|---|---|---|---|---|---|---|
| Rectangle (horizontal/vertical) | ₡23,500 | ₡26,000 | ₡26,500 | ₡32,000 | ₡29,500 | ₡37,000 |
| Square | ₡22,000 | ₡24,000 | ₡24,500 | ₡27,500 | ₡26,000 | ₡31,500 |
| Heart | ₡21,000 | ₡23,000 | ₡23,000 | ₡25,000 | ₡25,000 | ₡29,000 |
| Oval | ₡22,000 | ₡24,000 | ₡25,000 | ₡28,500 | ₡26,500 | ₡32,500 |
| Circle | ₡21,500 | ₡23,000 | ₡23,000 | ₡25,500 | ₡25,500 | ₡30,000 |
| Arch | ₡22,500 | ₡24,500 | ₡25,500 | ₡30,500 | ₡28,000 | ₡34,500 |
| Curved plate | ₡25,000 | ₡27,500 | ₡27,500 | ₡34,000 | ₡31,000 | ₡39,500 |
| Hexagon | ₡21,500 | ₡23,500 | ₡23,500 | ₡26,000 | ₡26,000 | ₡31,500 |
| Themed frames (rectangle plate) | ₡25,000 | ₡27,500 | ₡27,500 | ₡34,000 | ₡31,000 | ₡39,500 |

Cylinder, moon and sphere are one-piece lamps: the 2/4-face option does not apply and they are NOT repriced here (their current prices ₡22,500 / ₡19,500 were not recalculated). Caveat: large lamps may cost more than ₡4,000 to ship. Not committed; waits for Pablo's approval (rules.md rule 8).


## Lithophane prices, 1 face (box 9 cm deep) (Finance, 2026-12-25)
Same method as the by-shape section: 2-face variable cost minus one panel (P ₡776, M ₡1,205, L ₡1,551 incl. 10% failures); fixed ₡5,300 + shipping ₡4,000; price = cost / 0.7, rounded up to ₡500. ASSUMED, nothing printed.

| Shape | P | M | L |
|---|---|---|---|
| Rectangle | ₡22,500 | ₡24,500 | ₡27,500 |
| Square | ₡21,000 | ₡23,000 | ₡24,500 |
| Heart | ₡20,500 | ₡22,000 | ₡23,500 |
| Oval | ₡21,000 | ₡23,500 | ₡24,500 |
| Circle | ₡20,500 | ₡22,000 | ₡24,000 |
| Arch | ₡21,500 | ₡24,000 | ₡26,000 |
| Curved plate | ₡23,500 | ₡25,500 | ₡28,500 |
| Hexagon | ₡20,500 | ₡22,500 | ₡24,500 |
| Themed frames | ₡23,500 | ₡25,500 | ₡28,500 |

Not committed; waits for Pablo's approval.


## Correction: curved plate and themed frames (Finance, 2026-12-25)
Pablo pointed out the curved plate priced above the rectangle. Cause: an unmeasured x1.10 surcharge on curved plate and themed frames. Removed. The curved plate is only the lithophane plus LED base (measured STL 'con-base-led': P 70.1, M 87.5, L 99.0 cm3; no 9 cm box, no lid) and exists with 1 face only. Estimate: 100% fill at 1.24 g/cm3 (87/108/123 g, ~8.7/10.8/12.3 h), +10% failures, LED/cable ₡5,300, packaging ₡2,000/₡2,443/₡2,990, shipping ₡4,000, price = cost/0.7 rounded up to ₡500: curved plate P ₡19,000, M ₡20,000, L ₡21,000 (1 face only). Themed frames now equal the rectangle price for each size and number of faces (1 face ₡22,500/24,500/27,500; 2 faces ₡23,500/26,500/29,500; 4 faces ₡26,000/32,000/37,000). Other shapes unchanged. Not committed.
