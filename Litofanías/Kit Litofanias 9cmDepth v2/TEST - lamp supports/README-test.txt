LAMP SUPPORT / BRIDGE TEST PIECES (10x15 four-face lamp, one-piece body: integrated roof + bottom skirt)

The lamp body is ONE tall piece (116 x 116 x 166 mm): roof (3 mm) on top, a continuous 10 mm skirt ring at the bottom
(SKIRT_H) that ties the four corner posts together. Do not print the full body until these pieces are good.
PLA, profile "Claude HD Pro", 0.16 mm layers, brim 5 mm.

THE ONLY BRIDGES: printed roof-down, the skirt top (the window sill) hangs in the air over each window:
front sill 92 mm long x 1.6 mm, rear sill 94 mm x 2.0 mm (8 sills, 1341 mm2 in total). Supports are not practical there:
a support would have to stand 142 mm tall on a 1.6 mm strip (or inside the cavity on the roof plate).
So the plan is: bridge them (slow bridge speed, fan 100 %), and if the test sags, use the FALLBACK split skirt.

1) test-lamp-skirt-45mm_print-cut-face-down_BRIDGES.stl   (about 1.5 h)   <- THE IMPORTANT ONE
   Bottom 45 mm of the body (skirt + 35 mm of windows). Already in print position: cut face on the bed, skirt up.
   Print it with NO supports first. Settings to try: bridge speed 20-30 mm/s, bridge flow 90-95 %, fan 100 %,
   "thick bridges" OFF, nozzle 220-215 C for PLA. Look at:
   - the underside of the 8 sills (inside the windows): sag below 1 mm and no loose strands = pass;
   - the 4 mm panel slots go through the skirt (slide a 3.2 mm panel / 3 mm card through from the open end);
   - the skirt ring is continuous and the corner posts are tied together;
   - the base ring of the lamp base (print the real base from the kit) enters the skirt cavity by hand and the 8 ribs
     (0.4 mm) hold it; the 4 base pads enter the slots.
   Then try the same piece WITH tree supports only under the sills (Claude HD Pro, 45 deg, enforce supports on sills
   only) to compare: expect supports to be hard to remove inside the 1.6 mm skin.

2) test-lamp-top-40mm_print-roof-down.stl   (about 1 h)
   Top 40 mm: roof with 7 vent slots, 4 blind panel slots, windows, corner posts. Print roof-down, no supports.
   Look at the roof underside / vent edges, the thin 1.6 / 2.0 mm lips (straight, not wobbling), panel slot clearance.

3) FALLBACK-split-skirt/  (print only if test 1 sags)
   lamp-body-without-skirt_print-roof-down.stl : the body without the 10 mm skirt, roof on the bed, windows open at the
   bottom: NO bridges at all. lamp-skirt-ring_print-flat.stl : the skirt ring, printed flat. Glue the ring to the post
   bottoms with CA glue or silicone (butt joint: weaker than one piece).

Report what you see; RIB_H stays 0.4 mm.
