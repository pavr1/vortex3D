# Vortex 3D — Context for the marketing agency (Director and specialists)

Written 2026-12-24 for the agency agents in `~/.claude/agents/agencia/` (Director delegates to the rest). Applies ONLY to the company "Vortex 3D"; never mix with other companies (e.g. Pavra). Pablo and the agents talk in Spanish; files in this repo are in English (rules.md rule 10).
Items marked **[Pablo]** are facts Pablo gave in chat; they are not in any file on his Mac and must be confirmed before being used in public copy. Items marked **[file]** were read from real files.

## 1. Business
- 3D printing business of Pablo Villalobos in Costa Rica. Currency: colones (₡). Sells by order ("a pedido").
- Products: photo lithophane lamps, cube lamp, moon lamp, keychains (6 cm), boxes (9cmDepth kit). Emphasis: premium finish.
- One printer: Creality K2 Pro with a 4-color CFS (used for loading filaments, not for multicolor in one piece). One long print blocks all orders, so lead times matter. [file: CLAUDE.md]
- Multicolor = split the model by color, print each color separately, assemble (rules.md rule 4).
- Pablo is a beginner in 3D printing; Claude acts as consultant and gives one clear recommendation plus a request for a decision.

## 2. Paths (Pablo's Mac) [file]
- Root folder: `/Users/macbookpro/Documents/3D Printer`
- Repo (GitHub backup `https://github.com/pavr1/vortex3d`): `/Users/macbookpro/Documents/3D Printer/vortex3D`
  - `CLAUDE.md`, `rules.md` — project rules (read first)
  - `sources/` — `catalogo.json` (single source of the catalog and prices), `perfiles/` (Creality Print profiles), `litofanias-lid-fit-analysis.md`, `repo-tree.json`, and this file
  - `docs/` — 5 expert PDFs: Kit del vendedor 3D, Acabado Premium, Perfiles de Impresion listos, Kit de Marketing y fotografia, De la Impresora a la Primera venta
  - `apps/` — `merger` (Vortex Merger: lithophane panel + split by color), `seller` (customer store, shown to customers as "Vortex 3D"), `syncer`, `ideas`, `index.html` (panel "Vortex 3D nube"), flyers `Vortex3D-precios.jpg`, `Vortex3D-precios-simple.jpg`, `Vortex3D-como-pedir.jpg`
  - `Litofanías/` — `Kit Litofanias` (original kit) and `Kit Litofanias 9cmDepth v2` (current standard: 9 cm deep boxes, 55x55 porcelain base glued with silicone, lid ribs, 10x15 lamp with integrated roof and skirt), generators
  - `portal/`, `shared/`, `tools/`, `Logo/`, `STLs/`, `respaldos/`
- `/Users/macbookpro/Documents/3D Printer/STLS LISTOS` — ready-to-print models: Portalatas, Lamparas (Planetas, mascotas, owl and lion wall lamps), vasos, Michael Jackson.
- `/Users/macbookpro/Documents/3D Printer/Vortex 3D/Litofanías` — finished lithophane deliveries (STL + backlit simulation image).
- `/Users/macbookpro/Documents/3D Printer/Respaldo perfiles Creality` — profile backups.
- Not found on the Mac (as of 2026-12-24): matcher, price calculator, price proposal, conversion analysis, `apps/webapp` requirements. They may live in the cloud artifact "Vortex 3D nube" (https://claude.ai/artifact/6JToyjGUcckWgDcWUKnVtd). Ask Pablo before assuming their content.

## 3. Prices
### 3.0 Current prices (decided 2026-12-24, in force on branch `daily/2026-12-24` after Pablo's approval)
Photo lamp panels (Finanzas' recommended prices, minimum 30% margin of final price): S 10 cm ₡15,900; M 15 cm ₡17,000; L 20 cm ₡19,500; XL 30 cm ₡23,500. Keychains unchanged (1 = ₡3,000; 2-3 = ₡2,500; 4+ = ₡2,000). Free shipping from ₡10,000. Cylindrical and moon lamps, heart and sphere keep their old prices (not yet recalculated). Details and assumptions: `propuesta-precios-vortex3d.md`. Sections 3.1 and 3.2 below are the OLD tables, kept for history.

### 3.1 Old agreed prices **[Pablo]** (free shipping)
| Size | Price |
|---|---|
| S 10 cm | ₡8,500 |
| M 15 cm | ₡13,500 |
| L 20 cm | ₡23,500 |
| XL 30 cm | ₡45,000 |

Keychains 6 cm: 1 = ₡3,000; 2-3 = ₡2,500 each; 4+ = ₡2,000 each. Free shipping from ₡8,000 of order; **Pablo decided on 2026-12-24 to raise it to ₡10,000** (see `propuesta-precios-vortex3d.md`; flyers and Seller app still say ₡8,000 until he approves the update). (The flyers `apps/Vortex3D-precios*.jpg` still show the old prices and ₡8,000; they need to be redone.) [file]

### 3.2 Catalog prices currently in `sources/catalogo.json` (updated 2026-12-13) [file]
- Photo lithophane lamp panel: 10x10 ₡14,500; 15x10 ₡18,500; 20x15 ₡24,500; 30x20 ₡36,000 (print time ~4 h / 6 h / 10 h / 17 h)
- Cylindrical lithophane lamp 15 cm: ₡22,500. Moon lamp 15 cm: ₡19,500.
- Heart with LED candle base and one-piece sphere: "Por verificar" (not yet sellable).
- Discrepancy resolved on 2026-12-24: official prices are those in 3.0 (Finanzas' proposal).
- Lithophanes are made to order, minimum 4 days (Pablo's data in the Seller app).

## 4. Order process **[Pablo]**
- Orders are now registered directly in the Vortex Seller app (Pablo, 2026-12-24); public contact number **8844-3317** (Pablo's personal number). The old WhatsApp 6103-3136 is retired.
- Made to order; payment by SINPE Móvil to **8844-3317**, account holder Pablo Villalobos. Policy: 50% to start, 50% when photos/video are sent, before shipping; keychains under ₡10,000 pay 100% upfront (full text: `politica-de-pago-vortex3d.md`).
- Delivery by Correos de Costa Rica.
- **Payments: SINPE Móvil only for now (Pablo, 2026-12-24).** No card or payment gateway; do not mention cards, not even "coming soon". Gateway research is closed.
- Planned: an AI chat agent in Vortex Seller that searches models, shows images, quotes with official prices (no discounts), asks for payment BEFORE creating the order, takes the SINPE receipt, customer email and WhatsApp, and creates the order as "pending payment review"; Pablo checks the receipt against his SINPE and cancels the order if the payment is not found. Proposal only; nothing built yet.

## 5. Conversion analysis **[Pablo]**
- 12 leads did not buy. Probable cause: trust and the 100% upfront payment.
- Proposal: 50/50 payment, real photos of finished products, clear lead times.

## 6. Products and commercial status
- Lithophanes (photo panel, cylindrical, moon): sellable ("Sí") in the catalog. Process: remove background, black and white, adjust contrast/light, generate STL, always print with the **Claude Litofanías** profile (0.12 mm, 100% infill, no supports, brim). Minimum image thickness 0.74 mm, max 2.5 mm, 3 mm frame. Test 5x5 cm first. Warm diffuse light behind.
- Cube lamp, moon lamp: sellable per Pablo; check status with him.
- Keychains: 62 sellable models of 84 (22 licensed-brand characters have commercial use "NO" and are excluded from the store). Source: `sources/Catalogo/<name>/info.txt` on his Mac. Known issue: 3 keychains of 6 cm once took almost a day; profile "Llaveros HD Pro" (0.12 mm) is meant to fix it, real test pending.
- Boxes/lid kit "9cmDepth v2" under `Litofanías/Kit Litofanias 9cmDepth v2` (the older `Kit Litofanias 9cmDepth` was removed on 2026-12-24; v2 replaces it).
- Model packs in `STLS LISTOS` (portalatas, lamps, vasos, Michael Jackson): licensed characters (Monster, Nike, Michael Jackson) are NOT safe to sell publicly until Pablo confirms commercial use.
- Print profiles in Creality Print: Claude HD Pro, Claude HD Fast, Llaveros HD Pro, Superficies Irregulares, Claude Litofanías, Figuras HD Pro.

## 7. Pablo's rules for the agency
1. Every file lives inside `/Users/macbookpro/Documents/3D Printer`; ask Pablo where (options inside that folder) before creating a new file.
2. Claude/agents do all configuration. Never ask Pablo to change settings or slicer profiles by hand.
3. Reply in Spanish.
4. Lithophanes: always remind the profile "Claude Litofanías".
5. Project changes follow the branch → manual test → Pablo's approval → commit flow (rules.md rule 8). Nothing is committed without his approval.
6. The agency is shared across projects: do not overwrite other companies' data or global files.

## 8. Source control (GitHub) and daily routine [Pablo]
- Remote: `https://github.com/pavr1/vortex3D.git` (origin, local clone at `/Users/macbookpro/Documents/3D Printer/vortex3D`). Default branch: `main`.
- Agreed daily routine, run by the Director's agents: every day create a branch from the latest `main`, review the changes, get Pablo's approval, then commit, push and merge. Nothing is committed, pushed or merged to `main` without Pablo's explicit approval (rules.md rules 8, 12-18).

## 9. Pricing task for Finanzas (DONE 2026-12-24; kept for the reasoning) (agencia-finanzas) [Pablo, 2026-12-24]
- Pablo does not know which price table is official (section 3.1 vs 3.2). Finanzas must propose prices for every product, compared against both tables.
- Goal: recover at least 30% of the total sale price as margin. Coordinator's reading: margin = 30% of the final price, so price = cost / 0.7 (not cost x 1.3). Pablo's own words were "30% of 130, not 30 on 100"; confirm this reading with him before finalizing.
- Costs to include: filament, electricity, printing time on one printer, LED/base parts, packaging, failed prints, Correos de CR shipping (free for the customer above the threshold), SINPE fees if any.
- Output: proposed price per product and size, margin per product, and which products fall below 30%. Pablo approves final prices; then update `sources/catalogo.json`.

## 10. Open items
- Redo the price flyers (`apps/Vortex3D-precios.jpg`, `Vortex3D-precios-simple.jpg`, `Vortex3D-como-pedir.jpg`) with the new prices, ₡10,000 free shipping, contact 8844-3317 and the payment policy.
- Find or recreate matcher, price calculator, price proposal and the conversion analysis document.
- Real photos of finished products to build trust.
- Confirm commercial rights for licensed models before advertising them.
