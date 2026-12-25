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
