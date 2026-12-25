# Source: BlackNet3D (https://blacknet3d.com/)

Inventory of the PUBLIC catalog (listing only; nothing downloaded). Generated 2026-12-24 by `build_blacknet3d.py` from `_raw/blacknet3d-catalog.json`.

## Access
- Catalog, titles, categories and cover images: public API `GET /api/catalog` (no login).
- STL download links: NOT exposed publicly (`download_links_exposed: false`). The download link per model is `https://blacknet3d.com/api/library/download/<id>` and needs a member login. STL links are therefore pending until Pablo signs in.
- Descriptions: the catalog gives only title + category (no description text). Per-model pages may have more; not read yet.

## Licence evidence
- The public pages state no commercial licence per model. Rule applied (decided by Pablo, 2026-12-11/24): **No** = protected brands or characters (by category or by name keyword), **To verify** = no written licence but no known brand (kept, not discarded). **Yes** = none, because the source declares nothing.
- Colour-parts flag (`colour parts`): title contains multipart / multipieza / sin AMS / no AMS / multicolor. These models are made of separate parts per colour, which is what Pablo prints.

## Totals
- Unique models read: **4048** (the API paging shifts while new models are published, so ids are de-duplicated; ids range up to 4445, some may be missing and a second pass will fill gaps).
- Licence No (brands): **1392**. To verify: **2656**. Yes: **0**.
- With colour parts (multipart / sin AMS): **352**.

## Categories
| Category | Models | Colour parts | To verify | No |
|---|---|---|---|---|
| otros modelos | 1934 | 197 | 1709 | 225 |
| pokemon | 358 | 26 | 0 | 358 |
| stlflix | 155 | 0 | 0 | 155 |
| dragon ball | 129 | 24 | 0 | 129 |
| marvel | 100 | 12 | 0 | 100 |
| animales | 93 | 9 | 93 | 0 |
| personajes | 91 | 11 | 65 | 26 |
| utilidad | 85 | 0 | 80 | 5 |
| otros-modelos | 81 | 1 | 79 | 2 |
| hogar | 79 | 0 | 79 | 0 |
| lamparas | 78 | 0 | 68 | 10 |
| llavero | 74 | 0 | 70 | 4 |
| autos | 72 | 0 | 72 | 0 |
| mario | 69 | 12 | 0 | 69 |
| one piece | 51 | 4 | 0 | 51 |
| navidad | 43 | 0 | 41 | 2 |
| disney | 34 | 1 | 0 | 34 |
| dc | 32 | 1 | 0 | 32 |
| terror | 27 | 2 | 27 | 0 |
| joystick | 27 | 1 | 0 | 27 |
| halloween | 24 | 1 | 24 | 0 |
| dinosaurios | 24 | 0 | 24 | 0 |
| star wars | 22 | 4 | 0 | 22 |
| naruto | 19 | 5 | 0 | 19 |
| decoracion | 16 | 1 | 16 | 0 |
| flexy | 16 | 0 | 16 | 0 |
| sonic | 15 | 2 | 0 | 15 |
| harry potter | 15 | 4 | 0 | 15 |
| superheroes | 13 | 3 | 0 | 13 |
| minecraft | 12 | 0 | 0 | 12 |
| los simpsons | 11 | 0 | 4 | 7 |
| futbol | 9 | 0 | 7 | 2 |
| figuras | 8 | 1 | 5 | 3 |
| gta | 8 | 2 | 1 | 7 |
| one-piece | 8 | 1 | 4 | 4 |
| dragonball | 8 | 0 | 1 | 7 |
| sanrio | 7 | 1 | 1 | 6 |
| teenage-mutant-ninja-turtles | 7 | 3 | 7 | 0 |
| gatos | 7 | 0 | 7 | 0 |
| deportes | 6 | 0 | 5 | 1 |
| figuras personajes | 6 | 1 | 4 | 2 |
| looney | 6 | 1 | 6 | 0 |
| avatar | 6 | 1 | 6 | 0 |
| street fighter | 6 | 3 | 6 | 0 |
| friends | 6 | 0 | 6 | 0 |
| juegos de mesa | 5 | 0 | 5 | 0 |
| harry-potter | 5 | 2 | 5 | 0 |
| fantasia | 4 | 1 | 4 | 0 |
| scooby-doo | 4 | 0 | 4 | 0 |
| bluey | 4 | 0 | 3 | 1 |
| jujutsu-kaisen | 4 | 2 | 4 | 0 |
| motos | 4 | 0 | 4 | 0 |
| tom-y-jerry | 4 | 0 | 4 | 0 |
| my hero academia | 4 | 0 | 4 | 0 |
| roblox | 4 | 0 | 4 | 0 |
| simpson | 4 | 0 | 1 | 3 |
| vehiculos | 3 | 0 | 1 | 2 |
| looney tunes | 3 | 0 | 2 | 1 |
| bleach | 3 | 0 | 3 | 0 |
| transformers | 3 | 0 | 1 | 2 |
| zelda | 3 | 1 | 0 | 3 |
| south-park | 3 | 0 | 3 | 0 |
| videojuegos | 3 | 0 | 0 | 3 |
| basketball | 3 | 1 | 3 | 0 |
| spongebob | 3 | 3 | 3 | 0 |
| demon slayer | 3 | 1 | 2 | 1 |
| my-hero-academia | 3 | 0 | 3 | 0 |
| pixar | 3 | 1 | 3 | 0 |
| attack-on-titan | 3 | 2 | 3 | 0 |
| star-wars | 3 | 0 | 2 | 1 |
| anime | 2 | 0 | 0 | 2 |
| fortnite | 2 | 0 | 0 | 2 |
| rick and morty | 2 | 0 | 2 | 0 |
| street-fighter | 2 | 0 | 2 | 0 |
| bob-esponja | 2 | 0 | 2 | 0 |
| anime manga | 2 | 1 | 1 | 1 |
| rick-and-morty | 2 | 0 | 2 | 0 |
| armas | 2 | 0 | 2 | 0 |
| peliculas-y-series | 2 | 0 | 2 | 0 |
| perros | 2 | 0 | 2 | 0 |
| lord of the rings | 1 | 0 | 1 | 0 |
| death-note | 1 | 0 | 1 | 0 |
| fan art | 1 | 0 | 0 | 1 |
| fanart | 1 | 0 | 0 | 1 |
| comics | 1 | 0 | 1 | 0 |
| hunter-x-hunter | 1 | 0 | 1 | 0 |
| bob esponja | 1 | 0 | 1 | 0 |
| adventure-time | 1 | 0 | 1 | 0 |
| terminator | 1 | 1 | 1 | 0 |
| lord-of-the-rings | 1 | 1 | 1 | 0 |
| decoracion hogar | 1 | 0 | 1 | 0 |
| paw-patrol | 1 | 0 | 1 | 0 |
| miniaturas | 1 | 0 | 0 | 1 |
| comics y superheroes | 1 | 0 | 1 | 0 |
| figuras y personajes | 1 | 0 | 0 | 1 |
| personajes y franquicias | 1 | 0 | 1 | 0 |
| jurassic park | 1 | 0 | 1 | 0 |
| jurassic-park | 1 | 0 | 1 | 0 |
| godzilla | 1 | 0 | 1 | 0 |
| imanes | 1 | 0 | 1 | 0 |
| game-of-thrones | 1 | 0 | 1 | 0 |
| cosplay | 1 | 0 | 0 | 1 |
| tom-and-jerry | 1 | 0 | 1 | 0 |
| digimon | 1 | 0 | 1 | 0 |
| fifa | 1 | 0 | 1 | 0 |
| abejas | 1 | 0 | 1 | 0 |
| hogar-y-organizacion | 1 | 0 | 1 | 0 |
| animales-prehistoricos | 1 | 0 | 1 | 0 |
| peanuts | 1 | 0 | 1 | 0 |
| momias | 1 | 0 | 1 | 0 |
| zombis | 1 | 0 | 1 | 0 |
| flork | 1 | 0 | 1 | 0 |
| nintendo | 1 | 0 | 0 | 1 |
| monos | 1 | 0 | 1 | 0 |
| the-devil-wears-prada | 1 | 0 | 1 | 0 |
| stanley | 1 | 0 | 1 | 0 |
| aviones | 1 | 0 | 1 | 0 |
| skeleton | 1 | 0 | 1 | 0 |
| mortal-kombat | 1 | 0 | 1 | 0 |
| spawn | 1 | 0 | 1 | 0 |
| garfield | 1 | 0 | 1 | 0 |
| kpop | 1 | 0 | 1 | 0 |
| kpop-demon-hunters | 1 | 0 | 1 | 0 |

## Models by category

### otros modelos (1934)

#### Commercialisable candidates: To verify (1709)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004444 | Jason CWP |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/jason-cwp__BN3D-004444.jpg | https://blacknet3d.com/api/library/download/004444 (login) |
| BN3D-004429 | Cargadora frontal de juguete desmontable |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/cargadora-frontal-de-juguete-desmontable__BN3D-004429.jpg | https://blacknet3d.com/api/library/download/004429 (login) |
| BN3D-004423 | Perchero para escoba |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/perchero-para-escoba__BN3D-004423.jpg | https://blacknet3d.com/api/library/download/004423 (login) |
| BN3D-004422 | Swatter |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/swatter__BN3D-004422.jpg | https://blacknet3d.com/api/library/download/004422 (login) |
| BN3D-004421 | Frutera |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/frutera__BN3D-004421.jpg | https://blacknet3d.com/api/library/download/004421 (login) |
| BN3D-004420 | Escurridor de cubiertos |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/escurridor-de-cubiertos__BN3D-004420.jpg | https://blacknet3d.com/api/library/download/004420 (login) |
| BN3D-004419 | Soporte de almacenamiento |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/soporte-de-almacenamiento__BN3D-004419.jpg | https://blacknet3d.com/api/library/download/004419 (login) |
| BN3D-004418 | Dispensador Monster para 8 latas configurado |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/dispensador-monster-para-8-latas-configurado__BN3D-004418.jpg | https://blacknet3d.com/api/library/download/004418 (login) |
| BN3D-004416 | Soporte para hornear |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/soporte-para-hornear__BN3D-004416.jpg | https://blacknet3d.com/api/library/download/004416 (login) |
| BN3D-004414 | Versión completa remodelada |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/version-completa-remodelada__BN3D-004414.jpg | https://blacknet3d.com/api/library/download/004414 (login) |
| BN3D-004411 | Pinocho |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/pinocho__BN3D-004411.jpg | https://blacknet3d.com/api/library/download/004411 (login) |
| BN3D-004409 | Adorno navideño |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/adorno-navideno__BN3D-004409.jpg | https://blacknet3d.com/api/library/download/004409 (login) |
| BN3D-004406 | Árbol saltarín |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/arbol-saltarin__BN3D-004406.jpg | https://blacknet3d.com/api/library/download/004406 (login) |
| BN3D-004405 | Muñeco de nieve saltarín |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/muneco-de-nieve-saltarin__BN3D-004405.jpg | https://blacknet3d.com/api/library/download/004405 (login) |
| BN3D-004404 | Muñeco de nieve marshmallow articulado multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/12/muneco-de-nieve-marshmallow-articulado-multicolor__BN3D-004404.jpg | https://blacknet3d.com/api/library/download/004404 (login) |
| BN3D-004403 | Árbol de discos para barra |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/arbol-de-discos-para-barra__BN3D-004403.jpg | https://blacknet3d.com/api/library/download/004403 (login) |
| BN3D-004402 | Muñeco de nieve navideño de 53 cm |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/muneco-de-nieve-navideno-de-53-cm__BN3D-004402.jpg | https://blacknet3d.com/api/library/download/004402 (login) |
| BN3D-004396 | Estrella navideña tejida |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/estrella-navidena-tejida__BN3D-004396.jpg | https://blacknet3d.com/api/library/download/004396 (login) |
| BN3D-004393 | Broken Brick – Santa Claus |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/broken-brick-santa-claus__BN3D-004393.jpg | https://blacknet3d.com/api/library/download/004393 (login) |
| BN3D-004388 | Figura de acción de Timón y Pumbaa de El Rey León |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/figura-de-accion-de-timon-y-pumbaa-de-el-rey-leon__BN3D-004388.jpg | https://blacknet3d.com/api/library/download/004388 (login) |
| BN3D-004385 | Estante modular de esquina |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/estante-modular-de-esquina__BN3D-004385.jpg | https://blacknet3d.com/api/library/download/004385 (login) |
| BN3D-004384 | Cactus Scratcher y maceta |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/cactus-scratcher-y-maceta__BN3D-004384.jpg | https://blacknet3d.com/api/library/download/004384 (login) |
| BN3D-004383 | Grinch Ballz Knocker |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/grinch-ballz-knocker__BN3D-004383.jpg | https://blacknet3d.com/api/library/download/004383 (login) |
| BN3D-004375 | Personaje armado con espada y sombrero |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/personaje-armado-con-espada-y-sombrero__BN3D-004375.jpg | https://blacknet3d.com/api/library/download/004375 (login) |
| BN3D-004373 | Momo Ayase de Dandadan |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/momo-ayase-de-dandadan__BN3D-004373.jpg | https://blacknet3d.com/api/library/download/004373 (login) |
| BN3D-004371 | Dispenser para discos de algodón estilo japandi |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/dispenser-para-discos-de-algodon-estilo-japandi__BN3D-004371.jpg | https://blacknet3d.com/api/library/download/004371 (login) |
| BN3D-004370 | Visor réplica ’97 de Cyclops – prop para cosplay de X-Men |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/visor-replica-97-de-cyclops-prop-para-cosplay-de-x-men__BN3D-004370.jpg | https://blacknet3d.com/api/library/download/004370 (login) |
| BN3D-004368 | Mike Shinoda |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/mike-shinoda__BN3D-004368.jpg | https://blacknet3d.com/api/library/download/004368 (login) |
| BN3D-004367 | Emily |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/emily__BN3D-004367.jpg | https://blacknet3d.com/api/library/download/004367 (login) |
| BN3D-004366 | chester |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/chester__BN3D-004366.jpg | https://blacknet3d.com/api/library/download/004366 (login) |
| BN3D-004365 | Campana festiva y gota abierta — adorno dúo gratis |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/campana-festiva-y-gota-abierta-adorno-duo-gratis__BN3D-004365.jpg | https://blacknet3d.com/api/library/download/004365 (login) |
| BN3D-004363 | Guirnalda espiral y pino plisado |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/guirnalda-espiral-y-pino-plisado__BN3D-004363.jpg | https://blacknet3d.com/api/library/download/004363 (login) |
| BN3D-004362 | DingDong — Nomz |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/dingdong-nomz__BN3D-004362.jpg | https://blacknet3d.com/api/library/download/004362 (login) |
| BN3D-004361 | Estrellas navideñas con textura de tejido a crochet |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/estrellas-navidenas-con-textura-de-tejido-a-crochet__BN3D-004361.jpg | https://blacknet3d.com/api/library/download/004361 (login) |
| BN3D-004359 | Kevin Solo en Casa |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/kevin-solo-en-casa-cwp__BN3D-004359.jpg | https://blacknet3d.com/api/library/download/004359 (login) |
| BN3D-004355 | Llavero con logo de Grand Theft Auto VI "Vice City" |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/llavero-con-logo-de-grand-theft-auto-vi-vice-city__BN3D-004355.jpg | https://blacknet3d.com/api/library/download/004355 (login) |
| BN3D-004348 | Soporte para mando de caimán rosa |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-mando-de-caiman-rosa__BN3D-004348.jpg | https://blacknet3d.com/api/library/download/004348 (login) |
| BN3D-004341 | Caja de luz Grand Theft Auto VI – Ambientación neón |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/caja-de-luz-grand-theft-auto-vi-ambientacion-neon__BN3D-004341.jpg | https://blacknet3d.com/api/library/download/004341 (login) |
| BN3D-004333 | Slinky de mantequilla / juguete antiestrés / impreso en su lugar |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/slinky-de-mantequilla-juguete-antiestres-impreso-en-su-lugar__BN3D-004333.jpg | https://blacknet3d.com/api/library/download/004333 (login) |
| BN3D-004330 | Claude Spark resorte fidget sin AMS sin soportes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/claude-spark-resorte-fidget-sin-ams-sin-soportes__BN3D-004330.jpg | https://blacknet3d.com/api/library/download/004330 (login) |
| BN3D-004329 | Lindo juguete antiestrés de Halloween con resorte |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lindo-juguete-antiestres-de-halloween-con-resorte__BN3D-004329.jpg | https://blacknet3d.com/api/library/download/004329 (login) |
| BN3D-004328 | Salamandra elástica antiestrés PiP, sin AMS, sin soportes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/salamandra-elastica-antiestres-pip-sin-ams-sin-soportes__BN3D-004328.jpg | https://blacknet3d.com/api/library/download/004328 (login) |
| BN3D-004324 | Capibara lindo resorte fidget Print in Place sin AMS sin soporte | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/capibara-lindo-resorte-fidget-print-in-place-sin-ams-sin-soporte__BN3D-004324.jpg | https://blacknet3d.com/api/library/download/004324 (login) |
| BN3D-004323 | Alien lindo muelle fidget PiP sin AMS sin soporte | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/alien-lindo-muelle-fidget-pip-sin-ams-sin-soporte__BN3D-004323.jpg | https://blacknet3d.com/api/library/download/004323 (login) |
| BN3D-004322 | Rana linda spring fidget PiP sin AMS sin soporte | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/rana-linda-spring-fidget-pip-sin-ams-sin-soporte__BN3D-004322.jpg | https://blacknet3d.com/api/library/download/004322 (login) |
| BN3D-004319 | RenNavidad saltarín con resorte — impreso en una sola pieza |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/rennavidad-saltarin-con-resorte-impreso-en-una-sola-pieza__BN3D-004319.jpg | https://blacknet3d.com/api/library/download/004319 (login) |
| BN3D-004317 | Lagartija de resorte móvil — Tom |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lagartija-de-resorte-movil-tom__BN3D-004317.jpg | https://blacknet3d.com/api/library/download/004317 (login) |
| BN3D-004316 | Imán de nevera de lagarto saludando |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/iman-de-nevera-de-lagarto-saludando__BN3D-004316.jpg | https://blacknet3d.com/api/library/download/004316 (login) |
| BN3D-004311 | Senna 20 cm |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/senna-20-cm__BN3D-004311.jpg | https://blacknet3d.com/api/library/download/004311 (login) |
| BN3D-004307 | PICACHU |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/picachu__BN3D-004307.jpg | https://blacknet3d.com/api/library/download/004307 (login) |
| BN3D-004304 | Snoop Dogg V2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/snoop-dogg-v2__BN3D-004304.jpg | https://blacknet3d.com/api/library/download/004304 (login) |
| BN3D-004300 | Snoop Claus |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/snoop-claus__BN3D-004300.jpg | https://blacknet3d.com/api/library/download/004300 (login) |
| BN3D-004298 | Erizo flexible antiestrés |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/erizo-flexible-antiestres__BN3D-004298.jpg | https://blacknet3d.com/api/library/download/004298 (login) |
| BN3D-004296 | Cangrejo fantasma móvil |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/cangrejo-fantasma-movil__BN3D-004296.jpg | https://blacknet3d.com/api/library/download/004296 (login) |
| BN3D-004294 | Wick |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/wick__BN3D-004294.jpg | https://blacknet3d.com/api/library/download/004294 (login) |
| BN3D-004293 | No From Here estilo street wear sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/no-from-here-estilo-street-wear-sin-ams__BN3D-004293.jpg | https://blacknet3d.com/api/library/download/004293 (login) |
| BN3D-004290 | Patrick Star |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/patrick-star__BN3D-004290.jpg | https://blacknet3d.com/api/library/download/004290 (login) |
| BN3D-004288 | Star Lord |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/star-lord__BN3D-004288.jpg | https://blacknet3d.com/api/library/download/004288 (login) |
| BN3D-004287 | Roger Rabbit |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/roger-rabbit__BN3D-004287.jpg | https://blacknet3d.com/api/library/download/004287 (login) |
| BN3D-004285 | Duck Dodgers |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/duck-dodgers__BN3D-004285.jpg | https://blacknet3d.com/api/library/download/004285 (login) |
| BN3D-004284 | Porky Pig |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/porky-pig__BN3D-004284.jpg | https://blacknet3d.com/api/library/download/004284 (login) |
| BN3D-004283 | Muñeco de nieve |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/muneco-de-nieve__BN3D-004283.jpg | https://blacknet3d.com/api/library/download/004283 (login) |
| BN3D-004282 | Yosemite Sam |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/yosemite-sam__BN3D-004282.jpg | https://blacknet3d.com/api/library/download/004282 (login) |
| BN3D-004277 | Grinch |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/grinch__BN3D-004277.jpg | https://blacknet3d.com/api/library/download/004277 (login) |
| BN3D-004275 | Speedy Gonzales |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/speedy-gonzales__BN3D-004275.jpg | https://blacknet3d.com/api/library/download/004275 (login) |
| BN3D-004272 | Marty McFly con patinete |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/marty-mcfly-con-patinete__BN3D-004272.jpg | https://blacknet3d.com/api/library/download/004272 (login) |
| BN3D-004271 | Guardian of the Galaxy — Groot femenina con estilo urbano |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/guardian-of-the-galaxy-groot-femenina-con-estilo-urbano__BN3D-004271.jpg | https://blacknet3d.com/api/library/download/004271 (login) |
| BN3D-004270 | Soporte Papá Noel para panettone |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-papa-noel-para-panettone__BN3D-004270.jpg | https://blacknet3d.com/api/library/download/004270 (login) |
| BN3D-004269 | Soporte para celular mariposa |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-celular-mariposa__BN3D-004269.jpg | https://blacknet3d.com/api/library/download/004269 (login) |
| BN3D-004268 | Pug and Bug |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/pug-and-bug__BN3D-004268.jpg | https://blacknet3d.com/api/library/download/004268 (login) |
| BN3D-004267 | Edgar |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/edgar__BN3D-004267.jpg | https://blacknet3d.com/api/library/download/004267 (login) |
| BN3D-004266 | Agent K — Men in Black |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/agent-k-men-in-black__BN3D-004266.jpg | https://blacknet3d.com/api/library/download/004266 (login) |
| BN3D-004265 | Agent J de Men in Black |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/agent-j-de-men-in-black__BN3D-004265.jpg | https://blacknet3d.com/api/library/download/004265 (login) |
| BN3D-004264 | Batcycle Skin para eBike |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/batcycle-skin-para-ebike__BN3D-004264.jpg | https://blacknet3d.com/api/library/download/004264 (login) |
| BN3D-004260 | Rocky vs. Drago |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/rocky-vs-drago__BN3D-004260.jpg | https://blacknet3d.com/api/library/download/004260 (login) |
| BN3D-004258 | Accesorios Flexi Factory para Cascanueces y soldado de juguete |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/accesorios-flexi-factory-para-cascanueces-y-soldado-de-juguete__BN3D-004258.jpg | https://blacknet3d.com/api/library/download/004258 (login) |
| BN3D-004255 | Estuche para lima de uñas con forma de lápiz labial |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/estuche-para-lima-de-unas-con-forma-de-lapiz-labial__BN3D-004255.jpg | https://blacknet3d.com/api/library/download/004255 (login) |
| BN3D-004254 | Kit Card M4 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/kit-card-m4__BN3D-004254.jpg | https://blacknet3d.com/api/library/download/004254 (login) |
| BN3D-004253 | Cráneo con detalles de motor V8 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/craneo-con-detalles-de-motor-v8__BN3D-004253.jpg | https://blacknet3d.com/api/library/download/004253 (login) |
| BN3D-004252 | Broches y llaveros para la campaña Octubre Rosa |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/broches-y-llaveros-para-la-campana-octubre-rosa__BN3D-004252.jpg | https://blacknet3d.com/api/library/download/004252 (login) |
| BN3D-004251 | Stranger Things Max Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/stranger-things-max-chibi__BN3D-004251.jpg | https://blacknet3d.com/api/library/download/004251 (login) |
| BN3D-004250 | Karai Chibi de TMNT |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/karai-chibi-de-tmnt__BN3D-004250.jpg | https://blacknet3d.com/api/library/download/004250 (login) |
| BN3D-004249 | TMNT Donatello Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/tmnt-donatello-chibi__BN3D-004249.jpg | https://blacknet3d.com/api/library/download/004249 (login) |
| BN3D-004245 | Arcángel Uriel |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/arcangel-uriel__BN3D-004245.jpg | https://blacknet3d.com/api/library/download/004245 (login) |
| BN3D-004244 | Jesús Cristo, Padre Eterno |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/jesus-cristo-padre-eterno__BN3D-004244.jpg | https://blacknet3d.com/api/library/download/004244 (login) |
| BN3D-004243 | Jesus Cristo Ressuscitado |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/jesus-cristo-ressuscitado__BN3D-004243.jpg | https://blacknet3d.com/api/library/download/004243 (login) |
| BN3D-004242 | Nuestra Señora |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nuestra-senora__BN3D-004242.jpg | https://blacknet3d.com/api/library/download/004242 (login) |
| BN3D-004241 | Nossa Senhora Aparecida |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nossa-senhora-aparecida__BN3D-004241.jpg | https://blacknet3d.com/api/library/download/004241 (login) |
| BN3D-004240 | Nossa Senhora Aparecida 150 mm |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nossa-senhora-aparecida-150-mm__BN3D-004240.jpg | https://blacknet3d.com/api/library/download/004240 (login) |
| BN3D-004239 | Nossa Senhora com Menino Jesús |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nossa-senhora-com-menino-jesus__BN3D-004239.jpg | https://blacknet3d.com/api/library/download/004239 (login) |
| BN3D-004238 | Nossa Senhora da Imaculada Conceição |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nossa-senhora-da-imaculada-conceicao__BN3D-004238.jpg | https://blacknet3d.com/api/library/download/004238 (login) |
| BN3D-004237 | Nossa Senhora das Graças con rostro |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nossa-senhora-das-gracas-con-rostro__BN3D-004237.jpg | https://blacknet3d.com/api/library/download/004237 (login) |
| BN3D-004236 | Nossa Senhora de Fátima Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nossa-senhora-de-fatima-chibi__BN3D-004236.jpg | https://blacknet3d.com/api/library/download/004236 (login) |
| BN3D-004235 | Nossa Senhora de Fátima con corona sin cruz |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nossa-senhora-de-fatima-con-corona-sin-cruz__BN3D-004235.jpg | https://blacknet3d.com/api/library/download/004235 (login) |
| BN3D-004234 | Nossa Senhora de Guadalupe |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nossa-senhora-de-guadalupe__BN3D-004234.jpg | https://blacknet3d.com/api/library/download/004234 (login) |
| BN3D-004233 | Nossa Senhora Mãe de Jesus |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nossa-senhora-mae-de-jesus__BN3D-004233.jpg | https://blacknet3d.com/api/library/download/004233 (login) |
| BN3D-004232 | Nossa Senhora Oración 150 mm |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nossa-senhora-oracion-150-mm__BN3D-004232.jpg | https://blacknet3d.com/api/library/download/004232 (login) |
| BN3D-004231 | Nossa Senhora |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nossa-senhora__BN3D-004231.jpg | https://blacknet3d.com/api/library/download/004231 (login) |
| BN3D-004230 | Sagrada Familia pared 150 mm |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/sagrada-familia-pared-150-mm__BN3D-004230.jpg | https://blacknet3d.com/api/library/download/004230 (login) |
| BN3D-004229 | Sagrada Familia pared 150 mm sin fondo |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/sagrada-familia-pared-150-mm-sin-fondo__BN3D-004229.jpg | https://blacknet3d.com/api/library/download/004229 (login) |
| BN3D-004228 | Santa Ángela de la Cruz con aro |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/santa-angela-de-la-cruz-con-aro__BN3D-004228.jpg | https://blacknet3d.com/api/library/download/004228 (login) |
| BN3D-004227 | Santa Rita de Cássia 150 mm |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/santa-rita-de-cassia-150-mm__BN3D-004227.jpg | https://blacknet3d.com/api/library/download/004227 (login) |
| BN3D-004226 | Santa Terezinha |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/santa-terezinha__BN3D-004226.jpg | https://blacknet3d.com/api/library/download/004226 (login) |
| BN3D-004225 | Santo Antonio de Padua |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/santo-antonio-de-padua__BN3D-004225.jpg | https://blacknet3d.com/api/library/download/004225 (login) |
| BN3D-004219 | Vaso de River Plate con gallina |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/vaso-de-river-plate-con-gallina__BN3D-004219.jpg | https://blacknet3d.com/api/library/download/004219 (login) |
| BN3D-004218 | Vaso boca mono 500 cc |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/vaso-boca-mono-500-cc__BN3D-004218.jpg | https://blacknet3d.com/api/library/download/004218 (login) |
| BN3D-004217 | Vaso independiente Diablo 600 cuerpo reparado |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/vaso-independiente-diablo-600-cuerpo-reparado__BN3D-004217.jpg | https://blacknet3d.com/api/library/download/004217 (login) |
| BN3D-004216 | Vaso San Lorenzo Cuervo |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/vaso-san-lorenzo-cuervo__BN3D-004216.jpg | https://blacknet3d.com/api/library/download/004216 (login) |
| BN3D-004215 | Doc Brown |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/doc-brown__BN3D-004215.jpg | https://blacknet3d.com/api/library/download/004215 (login) |
| BN3D-004214 | Esqueceram de mim Harry |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/esqueceram-de-mim-harry__BN3D-004214.jpg | https://blacknet3d.com/api/library/download/004214 (login) |
| BN3D-004213 | Esqueceram de mim MARV |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/esqueceram-de-mim-marv__BN3D-004213.jpg | https://blacknet3d.com/api/library/download/004213 (login) |
| BN3D-004212 | Lámpara lightbox en estilo Grand Theft Auto |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lampara-lightbox-en-estilo-grand-theft-auto__BN3D-004212.jpg | https://blacknet3d.com/api/library/download/004212 (login) |
| BN3D-004211 | Yeti |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/yeti__BN3D-004211.jpg | https://blacknet3d.com/api/library/download/004211 (login) |
| BN3D-004210 | WildThang V1.1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/wildthang-v1-1__BN3D-004210.jpg | https://blacknet3d.com/api/library/download/004210 (login) |
| BN3D-004208 | Calavera de azúcar pintada |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/calavera-de-azucar-pintada__BN3D-004208.jpg | https://blacknet3d.com/api/library/download/004208 (login) |
| BN3D-004207 | Búho steampunk |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/buho-steampunk__BN3D-004207.jpg | https://blacknet3d.com/api/library/download/004207 (login) |
| BN3D-004203 | Michael Myers soporte de pared V2 pintado |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/michael-myers-soporte-de-pared-v2-pintado__BN3D-004203.jpg | https://blacknet3d.com/api/library/download/004203 (login) |
| BN3D-004202 | Max V2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/max-v2__BN3D-004202.jpg | https://blacknet3d.com/api/library/download/004202 (login) |
| BN3D-004201 | Marilyn Monroe v1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/marilyn-monroe-v1__BN3D-004201.jpg | https://blacknet3d.com/api/library/download/004201 (login) |
| BN3D-004200 | Ladybug pintada |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/ladybug-pintada__BN3D-004200.jpg | https://blacknet3d.com/api/library/download/004200 (login) |
| BN3D-004199 | Kong v1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/kong-v1__BN3D-004199.jpg | https://blacknet3d.com/api/library/download/004199 (login) |
| BN3D-004198 | Soporte de pared Voorhees |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-de-pared-voorhees__BN3D-004198.jpg | https://blacknet3d.com/api/library/download/004198 (login) |
| BN3D-004197 | sombrero con ojos |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/sombrero-con-ojos__BN3D-004197.jpg | https://blacknet3d.com/api/library/download/004197 (login) |
| BN3D-004196 | dobbie |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/dobbie__BN3D-004196.jpg | https://blacknet3d.com/api/library/download/004196 (login) |
| BN3D-004195 | Bigfoot hueco |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bigfoot-hueco__BN3D-004195.jpg | https://blacknet3d.com/api/library/download/004195 (login) |
| BN3D-004194 | bb v2 pintado final |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bb-v2-pintado-final__BN3D-004194.jpg | https://blacknet3d.com/api/library/download/004194 (login) |
| BN3D-004193 | abeja con ojos |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/abeja-con-ojos__BN3D-004193.jpg | https://blacknet3d.com/api/library/download/004193 (login) |
| BN3D-004192 | Baby Grinch v1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/baby-grinch-v1__BN3D-004192.jpg | https://blacknet3d.com/api/library/download/004192 (login) |
| BN3D-004191 | gorro de bebé Grinch |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/gorro-de-bebe-grinch__BN3D-004191.jpg | https://blacknet3d.com/api/library/download/004191 (login) |
| BN3D-004190 | Bebé demonio pintado |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bebe-demonio-pintado__BN3D-004190.jpg | https://blacknet3d.com/api/library/download/004190 (login) |
| BN3D-004189 | alien con ojos |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/alien-con-ojos__BN3D-004189.jpg | https://blacknet3d.com/api/library/download/004189 (login) |
| BN3D-004188 | Ojos Zha Zha imprimibles en 3D |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/ojos-zha-zha-imprimibles-en-3d__BN3D-004188.jpg | https://blacknet3d.com/api/library/download/004188 (login) |
| BN3D-004185 | Donald Maul |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/donald-maul__BN3D-004185.jpg | https://blacknet3d.com/api/library/download/004185 (login) |
| BN3D-004184 | Escudo Hylian de Link |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/escudo-hylian-de-link__BN3D-004184.jpg | https://blacknet3d.com/api/library/download/004184 (login) |
| BN3D-004181 | Todas las katanas de Kimetsu |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/todas-las-katanas-de-kimetsu__BN3D-004181.jpg | https://blacknet3d.com/api/library/download/004181 (login) |
| BN3D-004180 | Caja libro secreta Árbol de la Vida |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/caja-libro-secreta-arbol-de-la-vida__BN3D-004180.jpg | https://blacknet3d.com/api/library/download/004180 (login) |
| BN3D-004178 | Cara en la pared |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/cara-en-la-pared__BN3D-004178.jpg | https://blacknet3d.com/api/library/download/004178 (login) |
| BN3D-004177 | Tren de vapor Leviathan |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/tren-de-vapor-leviathan__BN3D-004177.jpg | https://blacknet3d.com/api/library/download/004177 (login) |
| BN3D-004173 | Lil Wayne |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lil-wayne__BN3D-004173.jpg | https://blacknet3d.com/api/library/download/004173 (login) |
| BN3D-004172 | Gotenks SS3 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/gotenks-ss3__BN3D-004172.jpg | https://blacknet3d.com/api/library/download/004172 (login) |
| BN3D-004171 | Busto de Ryomen Sukuna |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/busto-de-ryomen-sukuna__BN3D-004171.jpg | https://blacknet3d.com/api/library/download/004171 (login) |
| BN3D-004170 | Pegasus Seiya v1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/pegasus-seiya-v1__BN3D-004170.jpg | https://blacknet3d.com/api/library/download/004170 (login) |
| BN3D-004168 | Lámpara Cazador de Demonios — Aretes de Tanjiro |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lampara-cazador-de-demonios-aretes-de-tanjiro__BN3D-004168.jpg | https://blacknet3d.com/api/library/download/004168 (login) |
| BN3D-004167 | microárbol de Navidad |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/microarbol-de-navidad__BN3D-004167.jpg | https://blacknet3d.com/api/library/download/004167 (login) |
| BN3D-004164 | Pug y Bug |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/pug-y-bug__BN3D-004164.jpg | https://blacknet3d.com/api/library/download/004164 (login) |
| BN3D-004162 | Hombrecito de galleta enojado |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/hombrecito-de-galleta-enojado__BN3D-004162.jpg | https://blacknet3d.com/api/library/download/004162 (login) |
| BN3D-004161 | Organizador para bocadillos y bebidas Movie Tray |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/organizador-para-bocadillos-y-bebidas-movie-tray__BN3D-004161.jpg | https://blacknet3d.com/api/library/download/004161 (login) |
| BN3D-004160 | Soporte para control inspirado en Sub-Zero |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-control-inspirado-en-sub-zero__BN3D-004160.jpg | https://blacknet3d.com/api/library/download/004160 (login) |
| BN3D-004159 | Booster Gold Hands of Power |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/booster-gold-hands-of-power__BN3D-004159.jpg | https://blacknet3d.com/api/library/download/004159 (login) |
| BN3D-004155 | Varita mágica para tarjetas de crédito |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-para-tarjetas-de-credito__BN3D-004155.jpg | https://blacknet3d.com/api/library/download/004155 (login) |
| BN3D-004153 | Varita mágica giratoria del Grinch |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-del-grinch__BN3D-004153.jpg | https://blacknet3d.com/api/library/download/004153 (login) |
| BN3D-004151 | Varita giratoria My Melody No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-giratoria-my-melody-no-ams__BN3D-004151.jpg | https://blacknet3d.com/api/library/download/004151 (login) |
| BN3D-004150 | Muñeca K Pop con y sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/muneca-k-pop-con-y-sin-ams__BN3D-004150.jpg | https://blacknet3d.com/api/library/download/004150 (login) |
| BN3D-004146 | Varitas mágicas giratorias de Bluey y Bingo |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varitas-magicas-giratorias-de-bluey-y-bingo__BN3D-004146.jpg | https://blacknet3d.com/api/library/download/004146 (login) |
| BN3D-004141 | Varita mágica giratoria de Bob Esponja |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-bob-esponja__BN3D-004141.jpg | https://blacknet3d.com/api/library/download/004141 (login) |
| BN3D-004140 | Varita mágica giratoria de Buzz Lightyear |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-buzz-lightyear__BN3D-004140.jpg | https://blacknet3d.com/api/library/download/004140 (login) |
| BN3D-004137 | Varita Mágica Giratoria de Ladybug |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-ladybug__BN3D-004137.jpg | https://blacknet3d.com/api/library/download/004137 (login) |
| BN3D-004134 | Varita mágica giratoria de la Princesa Peach |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-la-princesa-peach__BN3D-004134.jpg | https://blacknet3d.com/api/library/download/004134 (login) |
| BN3D-004132 | Varita mágica giratoria de Garfield |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-garfield__BN3D-004132.jpg | https://blacknet3d.com/api/library/download/004132 (login) |
| BN3D-004131 | Varita mágica giratoria de Flash |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-flash__BN3D-004131.jpg | https://blacknet3d.com/api/library/download/004131 (login) |
| BN3D-004129 | Varita mágica giratoria de la figura de Thor |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-la-figura-de-thor__BN3D-004129.jpg | https://blacknet3d.com/api/library/download/004129 (login) |
| BN3D-004124 | Establo de Natividad Rústico con Estrella Separada |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/establo-de-natividad-rustico-con-estrella-separada__BN3D-004124.jpg | https://blacknet3d.com/api/library/download/004124 (login) |
| BN3D-004121 | Escalera gravitatoria: la bola atrapada gira sin parar / espiral imposible de atravesar antiestrés juguete |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/escalera-gravitatoria-la-bola-atrapada-gira-sin-parar-espiral-imposible-de-atravesar-antiestres-juguete__BN3D-004121.jpg | https://blacknet3d.com/api/library/download/004121 (login) |
| BN3D-004120 | Rodillo fidget espiral giratorio sensorial con púas |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/rodillo-fidget-espiral-giratorio-sensorial-con-puas__BN3D-004120.jpg | https://blacknet3d.com/api/library/download/004120 (login) |
| BN3D-004119 | Piña espiral con tope, impresión única, juguete de piña en espiral |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/pina-espiral-con-tope-impresion-unica-juguete-de-pina-en-espiral__BN3D-004119.jpg | https://blacknet3d.com/api/library/download/004119 (login) |
| BN3D-004118 | Fidget de bola espiral deslizante / llavero satisfactorio |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/fidget-de-bola-espiral-deslizante-llavero-satisfactorio__BN3D-004118.jpg | https://blacknet3d.com/api/library/download/004118 (login) |
| BN3D-004117 | Vaporera de bambú y dim sum / juguete inquietante espiral giratorio |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/vaporera-de-bambu-y-dim-sum-juguete-inquietante-espiral-giratorio__BN3D-004117.jpg | https://blacknet3d.com/api/library/download/004117 (login) |
| BN3D-004116 | Juguete antiestrés Vortex Ball – Núcleo giratorio |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/juguete-antiestres-vortex-ball-nucleo-giratorio__BN3D-004116.jpg | https://blacknet3d.com/api/library/download/004116 (login) |
| BN3D-004115 | Bola Vórtice |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bola-vortice__BN3D-004115.jpg | https://blacknet3d.com/api/library/download/004115 (login) |
| BN3D-004114 | Bao Buns retorcidos (dumplings virales, 15 rebanadas) |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bao-buns-retorcidos-dumplings-virales-15-rebanadas__BN3D-004114.jpg | https://blacknet3d.com/api/library/download/004114 (login) |
| BN3D-004113 | Minion Bonaparte |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/minion-bonaparte__BN3D-004113.jpg | https://blacknet3d.com/api/library/download/004113 (login) |
| BN3D-004112 | Mini Skywalker sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/mini-skywalker-sin-ams__BN3D-004112.jpg | https://blacknet3d.com/api/library/download/004112 (login) |
| BN3D-004109 | Minifigura de estilo bloque de Dustin Henderson |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/minifigura-de-estilo-bloque-de-dustin-henderson__BN3D-004109.jpg | https://blacknet3d.com/api/library/download/004109 (login) |
| BN3D-004108 | El Bolígrafo Fidget de Flash (Adorno de Cabeza Giratoria) |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/el-boligrafo-fidget-de-flash-adorno-de-cabeza-giratoria__BN3D-004108.jpg | https://blacknet3d.com/api/library/download/004108 (login) |
| BN3D-004107 | Pika Bat |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/pika-bat__BN3D-004107.jpg | https://blacknet3d.com/api/library/download/004107 (login) |
| BN3D-004106 | Agente J — Men in Black |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/agente-j-men-in-black__BN3D-004106.jpg | https://blacknet3d.com/api/library/download/004106 (login) |
| BN3D-004104 | Alvo Dumbledore tejido |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/alvo-dumbledore-tejido__BN3D-004104.jpg | https://blacknet3d.com/api/library/download/004104 (login) |
| BN3D-004103 | Minerva |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/minerva__BN3D-004103.jpg | https://blacknet3d.com/api/library/download/004103 (login) |
| BN3D-004102 | Albus Dumbledore |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/albus-dumbledore__BN3D-004102.jpg | https://blacknet3d.com/api/library/download/004102 (login) |
| BN3D-004101 | Voldt tejido a escala 100% |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/voldt-tejido-a-escala-100__BN3D-004101.jpg | https://blacknet3d.com/api/library/download/004101 (login) |
| BN3D-004100 | Kit modular para mini golf |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/kit-modular-para-mini-golf__BN3D-004100.jpg | https://blacknet3d.com/api/library/download/004100 (login) |
| BN3D-004088 | Nelly Rapper |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nelly-rapper__BN3D-004088.jpg | https://blacknet3d.com/api/library/download/004088 (login) |
| BN3D-004087 | J Cole A1 Mini |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/j-cole-a1-mini__BN3D-004087.jpg | https://blacknet3d.com/api/library/download/004087 (login) |
| BN3D-004085 | Diorama Procurando Nemo |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/diorama-procurando-nemo__BN3D-004085.jpg | https://blacknet3d.com/api/library/download/004085 (login) |
| BN3D-004083 | Caja de herramientas Vault-Tec de Fallout |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/caja-de-herramientas-vault-tec-de-fallout__BN3D-004083.jpg | https://blacknet3d.com/api/library/download/004083 (login) |
| BN3D-004082 | Jin-Woo versión normal |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/jin-woo-version-normal__BN3D-004082.jpg | https://blacknet3d.com/api/library/download/004082 (login) |
| BN3D-004081 | Omnitrix |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/omnitrix__BN3D-004081.jpg | https://blacknet3d.com/api/library/download/004081 (login) |
| BN3D-004075 | Flexi anguila morena |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/flexi-anguila-morena__BN3D-004075.jpg | https://blacknet3d.com/api/library/download/004075 (login) |
| BN3D-004074 | Delfín flexible |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/delfin-flexible__BN3D-004074.jpg | https://blacknet3d.com/api/library/download/004074 (login) |
| BN3D-004072 | Sasquatch Pisoteando |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/sasquatch-pisoteando__BN3D-004072.jpg | https://blacknet3d.com/api/library/download/004072 (login) |
| BN3D-004070 | Ludo Wiggly Warthog |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/ludo-wiggly-warthog__BN3D-004070.jpg | https://blacknet3d.com/api/library/download/004070 (login) |
| BN3D-004069 | Bulldog Francés |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bulldog-frances__BN3D-004069.jpg | https://blacknet3d.com/api/library/download/004069 (login) |
| BN3D-004067 | Canguro pateando |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/canguro-pateando__BN3D-004067.jpg | https://blacknet3d.com/api/library/download/004067 (login) |
| BN3D-004066 | Ludo — Iguana Icky |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/ludo-iguana-icky__BN3D-004066.jpg | https://blacknet3d.com/api/library/download/004066 (login) |
| BN3D-004065 | Ludo Husky |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/ludo-husky__BN3D-004065.jpg | https://blacknet3d.com/api/library/download/004065 (login) |
| BN3D-004064 | Ludo Doberman |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/ludo-doberman__BN3D-004064.jpg | https://blacknet3d.com/api/library/download/004064 (login) |
| BN3D-004063 | Lámpara de dragón |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lampara-de-dragon__BN3D-004063.jpg | https://blacknet3d.com/api/library/download/004063 (login) |
| BN3D-004058 | The Ice Spikes |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/the-ice-spikes__BN3D-004058.jpg | https://blacknet3d.com/api/library/download/004058 (login) |
| BN3D-004057 | La arena de la calavera |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/la-arena-de-la-calavera__BN3D-004057.jpg | https://blacknet3d.com/api/library/download/004057 (login) |
| BN3D-004056 | Soporte de pared para llaves con indicador de combustible |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-de-pared-para-llaves-con-indicador-de-combustible__BN3D-004056.jpg | https://blacknet3d.com/api/library/download/004056 (login) |
| BN3D-004055 | Caseta ARIRANG |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/caseta-arirang__BN3D-004055.jpg | https://blacknet3d.com/api/library/download/004055 (login) |
| BN3D-004054 | Cheeseman de CheeseParade Dummy 13 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/cheeseman-de-cheeseparade-dummy-13__BN3D-004054.jpg | https://blacknet3d.com/api/library/download/004054 (login) |
| BN3D-004053 | Gym Bro Capybara |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/gym-bro-capybara__BN3D-004053.jpg | https://blacknet3d.com/api/library/download/004053 (login) |
| BN3D-004051 | Puzzle sensorial de anatomía del cuerpo humano |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/puzzle-sensorial-de-anatomia-del-cuerpo-humano__BN3D-004051.jpg | https://blacknet3d.com/api/library/download/004051 (login) |
| BN3D-004049 | Caja plegable sin texto |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/caja-plegable-sin-texto__BN3D-004049.jpg | https://blacknet3d.com/api/library/download/004049 (login) |
| BN3D-004048 | Estacionamiento de juguetes de varios niveles con ascensor funcional |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/estacionamiento-de-juguetes-de-varios-niveles-con-ascensor-funcional__BN3D-004048.jpg | https://blacknet3d.com/api/library/download/004048 (login) |
| BN3D-004046 | Kurt Cobain |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/kurt-cobain__BN3D-004046.jpg | https://blacknet3d.com/api/library/download/004046 (login) |
| BN3D-004045 | Ozzy Osbourne |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/ozzy-osbourne__BN3D-004045.jpg | https://blacknet3d.com/api/library/download/004045 (login) |
| BN3D-004044 | Grande limón |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/grande-limon__BN3D-004044.jpg | https://blacknet3d.com/api/library/download/004044 (login) |
| BN3D-004043 | Porta grande para pastel de fresa |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/porta-grande-para-pastel-de-fresa__BN3D-004043.jpg | https://blacknet3d.com/api/library/download/004043 (login) |
| BN3D-004039 | DMX Rapper |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/dmx-rapper__BN3D-004039.jpg | https://blacknet3d.com/api/library/download/004039 (login) |
| BN3D-004038 | Bandeja navideña para dulces y chocolates |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bandeja-navidena-para-dulces-y-chocolates__BN3D-004038.jpg | https://blacknet3d.com/api/library/download/004038 (login) |
| BN3D-004037 | Estatua musculosa de 10 cm |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/estatua-musculosa-de-10-cm__BN3D-004037.jpg | https://blacknet3d.com/api/library/download/004037 (login) |
| BN3D-004036 | Busto de reina egipcia con tocado de Hathor |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/busto-de-reina-egipcia-con-tocado-de-hathor__BN3D-004036.jpg | https://blacknet3d.com/api/library/download/004036 (login) |
| BN3D-004035 | Cyber-Valkyrie |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/cyber-valkyrie__BN3D-004035.jpg | https://blacknet3d.com/api/library/download/004035 (login) |
| BN3D-004034 | Venus romana |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/venus-romana__BN3D-004034.jpg | https://blacknet3d.com/api/library/download/004034 (login) |
| BN3D-004032 | Señora Claus tejida |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/senora-claus-tejida__BN3D-004032.jpg | https://blacknet3d.com/api/library/download/004032 (login) |
| BN3D-004030 | Pequeña lámpara portavelas del bosque invernal |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/pequena-lampara-portavelas-del-bosque-invernal__BN3D-004030.jpg | https://blacknet3d.com/api/library/download/004030 (login) |
| BN3D-004029 | Kefla |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/kefla__BN3D-004029.jpg | https://blacknet3d.com/api/library/download/004029 (login) |
| BN3D-004028 | Diorama de Vegetto y Super Buu |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/diorama-de-vegetto-y-super-buu__BN3D-004028.jpg | https://blacknet3d.com/api/library/download/004028 (login) |
| BN3D-004027 | Cabeza metálica |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/cabeza-metalica__BN3D-004027.jpg | https://blacknet3d.com/api/library/download/004027 (login) |
| BN3D-004026 | Freezer forma final con extras |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/freezer-forma-final-con-extras__BN3D-004026.jpg | https://blacknet3d.com/api/library/download/004026 (login) |
| BN3D-004022 | Soporte de pared para escobas y mopas |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-de-pared-para-escobas-y-mopas__BN3D-004022.jpg | https://blacknet3d.com/api/library/download/004022 (login) |
| BN3D-004019 | Crazy Frog figura bobble con resorte y base con cierre giratorio |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/crazy-frog-figura-bobble-con-resorte-y-base-con-cierre-giratorio__BN3D-004019.jpg | https://blacknet3d.com/api/library/download/004019 (login) |
| BN3D-004016 | Robocop |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/robocop__BN3D-004016.jpg | https://blacknet3d.com/api/library/download/004016 (login) |
| BN3D-004013 | ArtFlex Cocodrilo |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/artflex-cocodrilo__BN3D-004013.jpg | https://blacknet3d.com/api/library/download/004013 (login) |
| BN3D-004011 | Hector Salamanca |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/hector-salamanca__BN3D-004011.jpg | https://blacknet3d.com/api/library/download/004011 (login) |
| BN3D-004007 | escultura de vela |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/escultura-de-vela__BN3D-004007.jpg | https://blacknet3d.com/api/library/download/004007 (login) |
| BN3D-004004 | Lámpara de gatito redondita |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lampara-de-gatito-redondita__BN3D-004004.jpg | https://blacknet3d.com/api/library/download/004004 (login) |
| BN3D-004001 | Linterna japonesa de pagoda |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/linterna-japonesa-de-pagoda__BN3D-004001.jpg | https://blacknet3d.com/api/library/download/004001 (login) |
| BN3D-003998 | Kpop Demon Hunters Chibi de Navidad |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/kpop-demon-hunters-chibi-de-navidad__BN3D-003998.jpg | https://blacknet3d.com/api/library/download/003998 (login) |
| BN3D-003995 | Power Rangers Yellow |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/power-rangers-yellow__BN3D-003995.jpg | https://blacknet3d.com/api/library/download/003995 (login) |
| BN3D-003994 | Casco rojo MMPR de Power Rangers |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/casco-rojo-mmpr-de-power-rangers__BN3D-003994.jpg | https://blacknet3d.com/api/library/download/003994 (login) |
| BN3D-003993 | Casco de la Ranger Rosa Kimberly Ann Hart de Mighty Morphin Power Rangers |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/casco-de-la-ranger-rosa-kimberly-ann-hart-de-mighty-morphin-power-rangers__BN3D-003993.jpg | https://blacknet3d.com/api/library/download/003993 (login) |
| BN3D-003992 | Casco clásico azul del Ranger Azul de Power Rangers Mighty Morphin |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/casco-clasico-azul-del-ranger-azul-de-power-rangers-mighty-morphin__BN3D-003992.jpg | https://blacknet3d.com/api/library/download/003992 (login) |
| BN3D-003989 | Inodoro |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/inodoro__BN3D-003989.jpg | https://blacknet3d.com/api/library/download/003989 (login) |
| BN3D-003988 | Cloud coloreado |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/cloud-coloreado__BN3D-003988.jpg | https://blacknet3d.com/api/library/download/003988 (login) |
| BN3D-003987 | Cesta para mercado de agricultores |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/cesta-para-mercado-de-agricultores__BN3D-003987.jpg | https://blacknet3d.com/api/library/download/003987 (login) |
| BN3D-003986 | MJ y Spidey |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/mj-y-spidey__BN3D-003986.jpg | https://blacknet3d.com/api/library/download/003986 (login) |
| BN3D-003985 | Llavero articulado flexible de Jesús |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/llavero-articulado-flexible-de-jesus__BN3D-003985.jpg | https://blacknet3d.com/api/library/download/003985 (login) |
| BN3D-003984 | Tapa dosificadora para bolsas con productos y alimento |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/tapa-dosificadora-para-bolsas-con-productos-y-alimento__BN3D-003984.jpg | https://blacknet3d.com/api/library/download/003984 (login) |
| BN3D-003981 | Modelo Airbus A380 a escala 1:144 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/modelo-airbus-a380-a-escala-1-144__BN3D-003981.jpg | https://blacknet3d.com/api/library/download/003981 (login) |
| BN3D-003980 | Rodillo texturizado con patrón de tierra agrietada |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/rodillo-texturizado-con-patron-de-tierra-agrietada__BN3D-003980.jpg | https://blacknet3d.com/api/library/download/003980 (login) |
| BN3D-003979 | Bote para dientes de leche |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bote-para-dientes-de-leche__BN3D-003979.jpg | https://blacknet3d.com/api/library/download/003979 (login) |
| BN3D-003976 | Espada |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/espada__BN3D-003976.jpg | https://blacknet3d.com/api/library/download/003976 (login) |
| BN3D-003974 | calavera PS5 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/calavera-ps5__BN3D-003974.jpg | https://blacknet3d.com/api/library/download/003974 (login) |
| BN3D-003973 | Soporte para control robot |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-control-robot__BN3D-003973.jpg | https://blacknet3d.com/api/library/download/003973 (login) |
| BN3D-003972 | Soporte para auriculares Resident Evil |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-auriculares-resident-evil__BN3D-003972.jpg | https://blacknet3d.com/api/library/download/003972 (login) |
| BN3D-003971 | Soporte para control Guy Fawkes (AMS) |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-control-guy-fawkes-ams__BN3D-003971.jpg | https://blacknet3d.com/api/library/download/003971 (login) |
| BN3D-003969 | Soporte para control Pokébola con base ensamblado |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-control-pokebola-con-base-ensamblado__BN3D-003969.jpg | https://blacknet3d.com/api/library/download/003969 (login) |
| BN3D-003968 | Bola DBZ |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bola-dbz__BN3D-003968.jpg | https://blacknet3d.com/api/library/download/003968 (login) |
| BN3D-003967 | Bola para control de la UEFA |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bola-para-control-de-la-uefa__BN3D-003967.jpg | https://blacknet3d.com/api/library/download/003967 (login) |
| BN3D-003966 | Soporte para gamepad y auriculares Mecha |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-gamepad-y-auriculares-mecha__BN3D-003966.jpg | https://blacknet3d.com/api/library/download/003966 (login) |
| BN3D-003965 | Nube taza |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nube-taza__BN3D-003965.jpg | https://blacknet3d.com/api/library/download/003965 (login) |
| BN3D-003963 | Estación de playa modular para plantar en la arena |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/estacion-de-playa-modular-para-plantar-en-la-arena__BN3D-003963.jpg | https://blacknet3d.com/api/library/download/003963 (login) |
| BN3D-003962 | BAKI cara solo para AMS |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/baki-cara-solo-para-ams__BN3D-003962.jpg | https://blacknet3d.com/api/library/download/003962 (login) |
| BN3D-003957 | Pingüino de ladrillo quebrado |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/pinguino-de-ladrillo-quebrado__BN3D-003957.jpg | https://blacknet3d.com/api/library/download/003957 (login) |
| BN3D-003956 | Tijolo Quebrado – Boneco de Neve |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/tijolo-quebrado-boneco-de-neve__BN3D-003956.jpg | https://blacknet3d.com/api/library/download/003956 (login) |
| BN3D-003954 | Betty Boop la diva vintage del jazz edición sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/betty-boop-la-diva-vintage-del-jazz-edicion-sin-ams__BN3D-003954.jpg | https://blacknet3d.com/api/library/download/003954 (login) |
| BN3D-003953 | Skeletor — Masters of the Universe — Estatua |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/skeletor-masters-of-the-universe-estatua__BN3D-003953.jpg | https://blacknet3d.com/api/library/download/003953 (login) |
| BN3D-003952 | Inserciones clásicas de horror para TV CRT retro, paquete de expansión |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/inserciones-clasicas-de-horror-para-tv-crt-retro-paquete-de-expansion__BN3D-003952.jpg | https://blacknet3d.com/api/library/download/003952 (login) |
| BN3D-003951 | Lámpara de dumpling |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lampara-de-dumpling__BN3D-003951.jpg | https://blacknet3d.com/api/library/download/003951 (login) |
| BN3D-003950 | Lámpara de turbina colgante |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lampara-de-turbina-colgante__BN3D-003950.jpg | https://blacknet3d.com/api/library/download/003950 (login) |
| BN3D-003949 | Lámpara de concha colgante |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lampara-de-concha-colgante__BN3D-003949.jpg | https://blacknet3d.com/api/library/download/003949 (login) |
| BN3D-003948 | Lámpara decorativa colgante |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lampara-decorativa-colgante__BN3D-003948.jpg | https://blacknet3d.com/api/library/download/003948 (login) |
| BN3D-003945 | Stormtrooper |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/stormtrooper__BN3D-003945.jpg | https://blacknet3d.com/api/library/download/003945 (login) |
| BN3D-003943 | Árbol V4 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/arbol-v4__BN3D-003943.jpg | https://blacknet3d.com/api/library/download/003943 (login) |
| BN3D-003942 | Bandeja con sombrero vaquero |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bandeja-con-sombrero-vaquero__BN3D-003942.jpg | https://blacknet3d.com/api/library/download/003942 (login) |
| BN3D-003941 | Caja ilusión fantasma |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/caja-ilusion-fantasma__BN3D-003941.jpg | https://blacknet3d.com/api/library/download/003941 (login) |
| BN3D-003940 | Tsuki |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/tsuki__BN3D-003940.jpg | https://blacknet3d.com/api/library/download/003940 (login) |
| BN3D-003939 | March 7th de Honkai Star Rail |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/march-7th-de-honkai-star-rail__BN3D-003939.jpg | https://blacknet3d.com/api/library/download/003939 (login) |
| BN3D-003938 | Arcade Miss Fortune |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/arcade-miss-fortune__BN3D-003938.jpg | https://blacknet3d.com/api/library/download/003938 (login) |
| BN3D-003937 | Batgirl (Barbara Gordon) |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/batgirl-barbara-gordon__BN3D-003937.jpg | https://blacknet3d.com/api/library/download/003937 (login) |
| BN3D-003935 | Catwoman NSFW |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/catwoman-nsfw__BN3D-003935.jpg | https://blacknet3d.com/api/library/download/003935 (login) |
| BN3D-003934 | FAN Misty |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/fan-misty__BN3D-003934.jpg | https://blacknet3d.com/api/library/download/003934 (login) |
| BN3D-003933 | Jessie |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/jessie__BN3D-003933.jpg | https://blacknet3d.com/api/library/download/003933 (login) |
| BN3D-003927 | Pequeño |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/pequeno__BN3D-003927.jpg | https://blacknet3d.com/api/library/download/003927 (login) |
| BN3D-003926 | Bandeja de cola de sirena |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bandeja-de-cola-de-sirena__BN3D-003926.jpg | https://blacknet3d.com/api/library/download/003926 (login) |
| BN3D-003925 | Soporte para torta con base de cerezas |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-torta-con-base-de-cerezas__BN3D-003925.jpg | https://blacknet3d.com/api/library/download/003925 (login) |
| BN3D-003924 | Ken Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/ken-chibi__BN3D-003924.jpg | https://blacknet3d.com/api/library/download/003924 (login) |
| BN3D-003923 | Camey Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/camey-chibi__BN3D-003923.jpg | https://blacknet3d.com/api/library/download/003923 (login) |
| BN3D-003922 | Yoko |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/yoko__BN3D-003922.jpg | https://blacknet3d.com/api/library/download/003922 (login) |
| BN3D-003921 | Shampoo — Ranma 1-2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/shampoo-ranma-1-2__BN3D-003921.jpg | https://blacknet3d.com/api/library/download/003921 (login) |
| BN3D-003920 | Mini arcángel Miguel sentado |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/mini-arcangel-miguel-sentado__BN3D-003920.jpg | https://blacknet3d.com/api/library/download/003920 (login) |
| BN3D-003919 | Virgen María |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/virgen-maria__BN3D-003919.jpg | https://blacknet3d.com/api/library/download/003919 (login) |
| BN3D-003918 | Rosario de ángel |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/rosario-de-angel__BN3D-003918.jpg | https://blacknet3d.com/api/library/download/003918 (login) |
| BN3D-003917 | cruz |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/cruz__BN3D-003917.jpg | https://blacknet3d.com/api/library/download/003917 (login) |
| BN3D-003916 | Embrión alienígena |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/embrion-alienigena__BN3D-003916.jpg | https://blacknet3d.com/api/library/download/003916 (login) |
| BN3D-003915 | Servilletero de Año Nuevo con forma de árbol de Navidad |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/servilletero-de-ano-nuevo-con-forma-de-arbol-de-navidad__BN3D-003915.jpg | https://blacknet3d.com/api/library/download/003915 (login) |
| BN3D-003914 | Composición navideña minimalista con escena de la natividad |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/composicion-navidena-minimalista-con-escena-de-la-natividad__BN3D-003914.jpg | https://blacknet3d.com/api/library/download/003914 (login) |
| BN3D-003911 | Concepto de avión Twin Porter |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/concepto-de-avion-twin-porter__BN3D-003911.jpg | https://blacknet3d.com/api/library/download/003911 (login) |
| BN3D-003910 | McDonnell Douglas MD-11 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/mcdonnell-douglas-md-11__BN3D-003910.jpg | https://blacknet3d.com/api/library/download/003910 (login) |
| BN3D-003909 | Panzer RC escala 1 a 10 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/panzer-rc-escala-1-a-10__BN3D-003909.jpg | https://blacknet3d.com/api/library/download/003909 (login) |
| BN3D-003908 | Horch 830 R Kübelwagen |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/horch-830-r-kubelwagen__BN3D-003908.jpg | https://blacknet3d.com/api/library/download/003908 (login) |
| BN3D-003907 | Horch 108 con cañón antiaéreo de 20 mm Flak 30 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/horch-108-con-canon-antiaereo-de-20-mm-flak-30__BN3D-003907.jpg | https://blacknet3d.com/api/library/download/003907 (login) |
| BN3D-003767 | Butterfree No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/butterfree-no-ams__BN3D-003767.jpg | https://blacknet3d.com/api/library/download/003767 (login) |
| BN3D-003765 | Dragonite No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/dragonite-no-ams__BN3D-003765.jpg | https://blacknet3d.com/api/library/download/003765 (login) |
| BN3D-003764 | Geodude V3 No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/geodude-v3-no-ams__BN3D-003764.jpg | https://blacknet3d.com/api/library/download/003764 (login) |
| BN3D-003761 | Togepi v2 No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/togepi-v2-no-ams__BN3D-003761.jpg | https://blacknet3d.com/api/library/download/003761 (login) |
| BN3D-003759 | Cubone No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/cubone-no-ams__BN3D-003759.jpg | https://blacknet3d.com/api/library/download/003759 (login) |
| BN3D-003754 | Lámpara navideña de hombre de jengibre |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lampara-navidena-de-hombre-de-jengibre__BN3D-003754.jpg | https://blacknet3d.com/api/library/download/003754 (login) |
| BN3D-003749 | Marilyn Monroe No AMS Multi-Part | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/marilyn-monroe-no-ams-multi-part__BN3D-003749.jpg | https://blacknet3d.com/api/library/download/003749 (login) |
| BN3D-003748 | Nightmare Frame The Nun |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nightmare-frame-the-nun__BN3D-003748.jpg | https://blacknet3d.com/api/library/download/003748 (login) |
| BN3D-003747 | Flexi Big Foot |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/flexi-big-foot__BN3D-003747.jpg | https://blacknet3d.com/api/library/download/003747 (login) |
| BN3D-003746 | Stay Chunkt Kit |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/stay-chunkt-kit__BN3D-003746.jpg | https://blacknet3d.com/api/library/download/003746 (login) |
| BN3D-003744 | Cabra dorada 2027 – alcancía de monedas de la suerte |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/cabra-dorada-2027-alcancia-de-monedas-de-la-suerte__BN3D-003744.jpg | https://blacknet3d.com/api/library/download/003744 (login) |
| BN3D-003743 | Huevo de juguete con cáscara |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/huevo-de-juguete-con-cascara__BN3D-003743.jpg | https://blacknet3d.com/api/library/download/003743 (login) |
| BN3D-003740 | Lápiz flexible con clicker |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/lapiz-flexible-con-clicker__BN3D-003740.jpg | https://blacknet3d.com/api/library/download/003740 (login) |
| BN3D-003739 | Regadera |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/regadera__BN3D-003739.jpg | https://blacknet3d.com/api/library/download/003739 (login) |
| BN3D-003737 | Twistmes Tree Linse |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/twistmes-tree-linse__BN3D-003737.jpg | https://blacknet3d.com/api/library/download/003737 (login) |
| BN3D-003736 | Kit educativo para manicure |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/kit-educativo-para-manicure__BN3D-003736.jpg | https://blacknet3d.com/api/library/download/003736 (login) |
| BN3D-003733 | Tortugas Ninja chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/tortugas-ninja-chibi__BN3D-003733.jpg | https://blacknet3d.com/api/library/download/003733 (login) |
| BN3D-003730 | Macca multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/macca-multiparts__BN3D-003730.jpg | https://blacknet3d.com/api/library/download/003730 (login) |
| BN3D-003726 | Torre lógica del cubo Rubik 3x3 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/torre-logica-del-cubo-rubik-3x3__BN3D-003726.jpg | https://blacknet3d.com/api/library/download/003726 (login) |
| BN3D-003725 | PuzzleCube |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/puzzlecube__BN3D-003725.jpg | https://blacknet3d.com/api/library/download/003725 (login) |
| BN3D-003724 | Juego de tres en raya tridimensional |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/juego-de-tres-en-raya-tridimensional__BN3D-003724.jpg | https://blacknet3d.com/api/library/download/003724 (login) |
| BN3D-003723 | Bonsái Tumble |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bonsai-tumble__BN3D-003723.jpg | https://blacknet3d.com/api/library/download/003723 (login) |
| BN3D-003722 | Reloj de Rowlet |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/reloj-de-rowlet__BN3D-003722.jpg | https://blacknet3d.com/api/library/download/003722 (login) |
| BN3D-003718 | Master Chief — Manos de poder |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/master-chief-manos-de-poder__BN3D-003718.jpg | https://blacknet3d.com/api/library/download/003718 (login) |
| BN3D-003715 | Stan Lee y los niños |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/stan-lee-y-los-ninos__BN3D-003715.jpg | https://blacknet3d.com/api/library/download/003715 (login) |
| BN3D-003714 | Chip y Dale: Guardianes Rescatadores |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/chip-y-dale-guardianes-rescatadores__BN3D-003714.jpg | https://blacknet3d.com/api/library/download/003714 (login) |
| BN3D-003712 | Chibi Skeletor |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/chibi-skeletor__BN3D-003712.jpg | https://blacknet3d.com/api/library/download/003712 (login) |
| BN3D-003711 | BeetleDuck |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/beetleduck__BN3D-003711.jpg | https://blacknet3d.com/api/library/download/003711 (login) |
| BN3D-003708 | Raphael MTG |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/raphael-mtg__BN3D-003708.jpg | https://blacknet3d.com/api/library/download/003708 (login) |
| BN3D-003706 | Parca triste: esqueleto adorable con pantuflas de conejo |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/parca-triste-esqueleto-adorable-con-pantuflas-de-conejo__BN3D-003706.jpg | https://blacknet3d.com/api/library/download/003706 (login) |
| BN3D-003701 | Palo giratorio con cangrejos |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/palo-giratorio-con-cangrejos__BN3D-003701.jpg | https://blacknet3d.com/api/library/download/003701 (login) |
| BN3D-003700 | Lámpara de hongo |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/lampara-de-hongo__BN3D-003700.jpg | https://blacknet3d.com/api/library/download/003700 (login) |
| BN3D-003697 | Chibi Station — Jason |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/chibi-station-jason__BN3D-003697.jpg | https://blacknet3d.com/api/library/download/003697 (login) |
| BN3D-003696 | Figura de fantasmas familiares para hora de cuentos |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/figura-de-fantasmas-familiares-para-hora-de-cuentos__BN3D-003696.jpg | https://blacknet3d.com/api/library/download/003696 (login) |
| BN3D-003694 | Jack Torrance |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/jack-torrance__BN3D-003694.jpg | https://blacknet3d.com/api/library/download/003694 (login) |
| BN3D-003693 | Sam |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/sam__BN3D-003693.jpg | https://blacknet3d.com/api/library/download/003693 (login) |
| BN3D-003692 | 50 Cent |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/50-cent__BN3D-003692.jpg | https://blacknet3d.com/api/library/download/003692 (login) |
| BN3D-003690 | Tony Montana |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/tony-montana__BN3D-003690.jpg | https://blacknet3d.com/api/library/download/003690 (login) |
| BN3D-003689 | Blade |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/blade__BN3D-003689.jpg | https://blacknet3d.com/api/library/download/003689 (login) |
| BN3D-003687 | Jules Winnfield |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/jules-winnfield__BN3D-003687.jpg | https://blacknet3d.com/api/library/download/003687 (login) |
| BN3D-003686 | Fan art de Predator sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/fan-art-de-predator-sin-ams__BN3D-003686.jpg | https://blacknet3d.com/api/library/download/003686 (login) |
| BN3D-003685 | Nosferatu |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/nosferatu__BN3D-003685.jpg | https://blacknet3d.com/api/library/download/003685 (login) |
| BN3D-003684 | Breloques deportivos |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/breloques-deportivos__BN3D-003684.jpg | https://blacknet3d.com/api/library/download/003684 (login) |
| BN3D-003683 | Tabletas |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/tabletas__BN3D-003683.jpg | https://blacknet3d.com/api/library/download/003683 (login) |
| BN3D-003682 | Guantes |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/guantes__BN3D-003682.jpg | https://blacknet3d.com/api/library/download/003682 (login) |
| BN3D-003676 | Helado espeluznante con cara de grito – figura de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/helado-espeluznante-con-cara-de-grito-figura-de-halloween__BN3D-003676.jpg | https://blacknet3d.com/api/library/download/003676 (login) |
| BN3D-003675 | LatteShot cámara para arte en café |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/latteshot-camara-para-arte-en-cafe__BN3D-003675.jpg | https://blacknet3d.com/api/library/download/003675 (login) |
| BN3D-003672 | Kratos chibi No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/kratos-chibi-no-ams__BN3D-003672.jpg | https://blacknet3d.com/api/library/download/003672 (login) |
| BN3D-003671 | Mikey fan art sin AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/mikey-fan-art-sin-ams-multiparts__BN3D-003671.jpg | https://blacknet3d.com/api/library/download/003671 (login) |
| BN3D-003670 | Donatello fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/donatello-fan-art-no-ams-multiparts__BN3D-003670.jpg | https://blacknet3d.com/api/library/download/003670 (login) |
| BN3D-003667 | Hannibal Lecter |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/hannibal-lecter__BN3D-003667.jpg | https://blacknet3d.com/api/library/download/003667 (login) |
| BN3D-003665 | Capibara Urban Style |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/capibara-urban-style__BN3D-003665.jpg | https://blacknet3d.com/api/library/download/003665 (login) |
| BN3D-003663 | Dragón Ball Z |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/dragon-ball-z__BN3D-003663.jpg | https://blacknet3d.com/api/library/download/003663 (login) |
| BN3D-003662 | Jerry Mouse hip hop urban vibes fanart |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/jerry-mouse-hip-hop-urban-vibes-fanart__BN3D-003662.jpg | https://blacknet3d.com/api/library/download/003662 (login) |
| BN3D-003660 | Scrooge McDuck All |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/scrooge-mcduck-all__BN3D-003660.jpg | https://blacknet3d.com/api/library/download/003660 (login) |
| BN3D-003659 | Jerry estilo urbano multipart No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/jerry-estilo-urbano-multipart-no-ams__BN3D-003659.jpg | https://blacknet3d.com/api/library/download/003659 (login) |
| BN3D-003657 | Rocksteady |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/rocksteady__BN3D-003657.jpg | https://blacknet3d.com/api/library/download/003657 (login) |
| BN3D-003656 | Bebop |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/bebop__BN3D-003656.jpg | https://blacknet3d.com/api/library/download/003656 (login) |
| BN3D-003655 | Colección de ruedas estilo toon para autos (12 rines) |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/coleccion-de-ruedas-estilo-toon-para-autos-12-rines__BN3D-003655.jpg | https://blacknet3d.com/api/library/download/003655 (login) |
| BN3D-003654 | Elmer J. Fudd edición Peaky Blinders No AMS multi | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/elmer-j-fudd-edicion-peaky-blinders-no-ams-multi__BN3D-003654.jpg | https://blacknet3d.com/api/library/download/003654 (login) |
| BN3D-003651 | Cubiertas F1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/cubiertas-f1__BN3D-003651.jpg | https://blacknet3d.com/api/library/download/003651 (login) |
| BN3D-003650 | Figuras chibi de Sung Jin Woo |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/figuras-chibi-de-sung-jin-woo__BN3D-003650.jpg | https://blacknet3d.com/api/library/download/003650 (login) |
| BN3D-003649 | Soporte para control con cuernos demoníacos universal |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-control-con-cuernos-demoniacos-universal__BN3D-003649.jpg | https://blacknet3d.com/api/library/download/003649 (login) |
| BN3D-003647 | ANGEL 002 — accesorio para auriculares |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/angel-002-accesorio-para-auriculares__BN3D-003647.jpg | https://blacknet3d.com/api/library/download/003647 (login) |
| BN3D-003645 | Memento Mori Skull soporte para control |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/memento-mori-skull-soporte-para-control__BN3D-003645.jpg | https://blacknet3d.com/api/library/download/003645 (login) |
| BN3D-003643 | Pilar musical columna antigua |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/pilar-musical-columna-antigua__BN3D-003643.jpg | https://blacknet3d.com/api/library/download/003643 (login) |
| BN3D-003638 | Chew it Tapa de dock y soporte para control |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/chew-it-tapa-de-dock-y-soporte-para-control__BN3D-003638.jpg | https://blacknet3d.com/api/library/download/003638 (login) |
| BN3D-003635 | Soporte para control Mimikyu |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-control-mimikyu__BN3D-003635.jpg | https://blacknet3d.com/api/library/download/003635 (login) |
| BN3D-003634 | Soporte para control de Hollow Knight Hornet |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-control-de-hollow-knight-hornet__BN3D-003634.jpg | https://blacknet3d.com/api/library/download/003634 (login) |
| BN3D-003632 | Soporte para auriculares tipo 2, estilo 2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-auriculares-tipo-2-estilo-2__BN3D-003632.jpg | https://blacknet3d.com/api/library/download/003632 (login) |
| BN3D-003628 | Estatua de Leatherface |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/estatua-de-leatherface__BN3D-003628.jpg | https://blacknet3d.com/api/library/download/003628 (login) |
| BN3D-003627 | Pinhead fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/pinhead-fan-art-no-ams-multiparts__BN3D-003627.jpg | https://blacknet3d.com/api/library/download/003627 (login) |
| BN3D-003623 | Geco con resorte 3 0 |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/geco-con-resorte-3-0__BN3D-003623.jpg | https://blacknet3d.com/api/library/download/003623 (login) |
| BN3D-003622 | Cráneo divertido estilo chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/craneo-divertido-estilo-chibi__BN3D-003622.jpg | https://blacknet3d.com/api/library/download/003622 (login) |
| BN3D-003619 | Skull Boy |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/skull-boy__BN3D-003619.jpg | https://blacknet3d.com/api/library/download/003619 (login) |
| BN3D-003618 | Skelator |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/skelator__BN3D-003618.jpg | https://blacknet3d.com/api/library/download/003618 (login) |
| BN3D-003614 | Máscaras de Lock, Shock y Barrel |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/mascaras-de-lock-shock-y-barrel__BN3D-003614.jpg | https://blacknet3d.com/api/library/download/003614 (login) |
| BN3D-003613 | Casa de Jack Skellington |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/casa-de-jack-skellington__BN3D-003613.jpg | https://blacknet3d.com/api/library/download/003613 (login) |
| BN3D-003612 | Pumpkin King |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/pumpkin-king__BN3D-003612.jpg | https://blacknet3d.com/api/library/download/003612 (login) |
| BN3D-003611 | Sally de El extraño mundo de Jack |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/sally-de-el-extrano-mundo-de-jack__BN3D-003611.jpg | https://blacknet3d.com/api/library/download/003611 (login) |
| BN3D-003609 | Jack Skellington tamaño real |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/jack-skellington-tamano-real__BN3D-003609.jpg | https://blacknet3d.com/api/library/download/003609 (login) |
| BN3D-003603 | Harley Quinn NSFW |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/harley-quinn-nsfw__BN3D-003603.jpg | https://blacknet3d.com/api/library/download/003603 (login) |
| BN3D-003602 | Skeleton 2 con llave |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/skeleton-2-con-llave__BN3D-003602.jpg | https://blacknet3d.com/api/library/download/003602 (login) |
| BN3D-003601 | casa de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/casa-de-halloween__BN3D-003601.jpg | https://blacknet3d.com/api/library/download/003601 (login) |
| BN3D-003599 | Ghostface |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/ghostface__BN3D-003599.jpg | https://blacknet3d.com/api/library/download/003599 (login) |
| BN3D-003597 | Purity Seals |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/purity-seals__BN3D-003597.jpg | https://blacknet3d.com/api/library/download/003597 (login) |
| BN3D-003596 | Poliwhirl vibes de verano |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/poliwhirl-vibes-de-verano__BN3D-003596.jpg | https://blacknet3d.com/api/library/download/003596 (login) |
| BN3D-003594 | Nemesis — Merge Project Figures |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/nemesis-merge-project-figures__BN3D-003594.jpg | https://blacknet3d.com/api/library/download/003594 (login) |
| BN3D-003591 | Tarjeta póster de X Men |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/tarjeta-poster-de-x-men__BN3D-003591.jpg | https://blacknet3d.com/api/library/download/003591 (login) |
| BN3D-003589 | Five Seven llavero fidget con acción deslizante |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/five-seven-llavero-fidget-con-accion-deslizante__BN3D-003589.jpg | https://blacknet3d.com/api/library/download/003589 (login) |
| BN3D-003588 | Casa de hada linda V2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/casa-de-hada-linda-v2__BN3D-003588.jpg | https://blacknet3d.com/api/library/download/003588 (login) |
| BN3D-003587 | Casa de hada encantadora |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/casa-de-hada-encantadora__BN3D-003587.jpg | https://blacknet3d.com/api/library/download/003587 (login) |
| BN3D-003586 | Casas de hadas: la manzana |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/casas-de-hadas-la-manzana__BN3D-003586.jpg | https://blacknet3d.com/api/library/download/003586 (login) |
| BN3D-003585 | Casas de hadas — La campana de pimiento |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/casas-de-hadas-la-campana-de-pimiento__BN3D-003585.jpg | https://blacknet3d.com/api/library/download/003585 (login) |
| BN3D-003584 | Casas de hadas — La calabaza |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/casas-de-hadas-la-calabaza__BN3D-003584.jpg | https://blacknet3d.com/api/library/download/003584 (login) |
| BN3D-003583 | Casas de hadas — la tetera |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/casas-de-hadas-la-tetera__BN3D-003583.jpg | https://blacknet3d.com/api/library/download/003583 (login) |
| BN3D-003582 | Casas de hadas — Rosa del Día de San Valentín |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/casas-de-hadas-rosa-del-dia-de-san-valentin__BN3D-003582.jpg | https://blacknet3d.com/api/library/download/003582 (login) |
| BN3D-003581 | Casas de hadas: la pera |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/casas-de-hadas-la-pera__BN3D-003581.jpg | https://blacknet3d.com/api/library/download/003581 (login) |
| BN3D-003580 | Casita de hadas berenjena |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/casita-de-hadas-berenjena__BN3D-003580.jpg | https://blacknet3d.com/api/library/download/003580 (login) |
| BN3D-003578 | Akuma Nihmune (Numi) |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/akuma-nihmune-numi__BN3D-003578.jpg | https://blacknet3d.com/api/library/download/003578 (login) |
| BN3D-003576 | Frankenstein multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/frankenstein-multicolor__BN3D-003576.jpg | https://blacknet3d.com/api/library/download/003576 (login) |
| BN3D-003575 | Lámpara esfera Kraken |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/lampara-esfera-kraken__BN3D-003575.jpg | https://blacknet3d.com/api/library/download/003575 (login) |
| BN3D-003574 | Gotenks Winky Studio |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/gotenks-winky-studio__BN3D-003574.jpg | https://blacknet3d.com/api/library/download/003574 (login) |
| BN3D-003572 | Armadura completa de Lord Drakkon |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/armadura-completa-de-lord-drakkon__BN3D-003572.jpg | https://blacknet3d.com/api/library/download/003572 (login) |
| BN3D-003569 | Armadura de Helldivers 2: Héroe de la Federación |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/armadura-de-helldivers-2-heroe-de-la-federacion__BN3D-003569.jpg | https://blacknet3d.com/api/library/download/003569 (login) |
| BN3D-003568 | Republic Commando Remaster |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/republic-commando-remaster__BN3D-003568.jpg | https://blacknet3d.com/api/library/download/003568 (login) |
| BN3D-003566 | Colección Enies Lobby |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/coleccion-enies-lobby__BN3D-003566.jpg | https://blacknet3d.com/api/library/download/003566 (login) |
| BN3D-003563 | Caja para anillo con mecanismo de apertura por tirón |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/caja-para-anillo-con-mecanismo-de-apertura-por-tiron__BN3D-003563.jpg | https://blacknet3d.com/api/library/download/003563 (login) |
| BN3D-003562 | Harley Quinn base vibes urbanas fan art |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/harley-quinn-base-vibes-urbanas-fan-art__BN3D-003562.jpg | https://blacknet3d.com/api/library/download/003562 (login) |
| BN3D-003558 | Blair Soul Eater |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/blair-soul-eater__BN3D-003558.jpg | https://blacknet3d.com/api/library/download/003558 (login) |
| BN3D-003557 | Shao Kahn fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/shao-kahn-fan-art-no-ams-multiparts__BN3D-003557.jpg | https://blacknet3d.com/api/library/download/003557 (login) |
| BN3D-003556 | Goro fan art sin AMS multiparte Mortal Kombat | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/goro-fan-art-sin-ams-multiparte-mortal-kombat__BN3D-003556.jpg | https://blacknet3d.com/api/library/download/003556 (login) |
| BN3D-003552 | Figurita |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/figurita__BN3D-003552.jpg | https://blacknet3d.com/api/library/download/003552 (login) |
| BN3D-003551 | Chocolate articulada |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/chocolate-articulada__BN3D-003551.jpg | https://blacknet3d.com/api/library/download/003551 (login) |
| BN3D-003550 | Warrior kitten |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/warrior-kitten__BN3D-003550.jpg | https://blacknet3d.com/api/library/download/003550 (login) |
| BN3D-003549 | Sid Wilson de Slipknot |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/sid-wilson-de-slipknot__BN3D-003549.jpg | https://blacknet3d.com/api/library/download/003549 (login) |
| BN3D-003548 | Jim Root de Slipknot |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/jim-root-de-slipknot__BN3D-003548.jpg | https://blacknet3d.com/api/library/download/003548 (login) |
| BN3D-003547 | Joey Jordison de Slipknot |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/joey-jordison-de-slipknot__BN3D-003547.jpg | https://blacknet3d.com/api/library/download/003547 (login) |
| BN3D-003546 | Craig Jones de Slipknot |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/craig-jones-de-slipknot__BN3D-003546.jpg | https://blacknet3d.com/api/library/download/003546 (login) |
| BN3D-003545 | Shawn “Palhaço” Crahan de Slipknot |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/shawn-palhaco-crahan-de-slipknot__BN3D-003545.jpg | https://blacknet3d.com/api/library/download/003545 (login) |
| BN3D-003544 | Mick Thomson de Slipknot |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/mick-thomson-de-slipknot__BN3D-003544.jpg | https://blacknet3d.com/api/library/download/003544 (login) |
| BN3D-003543 | Chris Fehn de Slipknot |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/chris-fehn-de-slipknot__BN3D-003543.jpg | https://blacknet3d.com/api/library/download/003543 (login) |
| BN3D-003542 | Corey Taylor de Slipknot |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/corey-taylor-de-slipknot__BN3D-003542.jpg | https://blacknet3d.com/api/library/download/003542 (login) |
| BN3D-003541 | Crash In Mecha Bandicoot |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/crash-in-mecha-bandicoot__BN3D-003541.jpg | https://blacknet3d.com/api/library/download/003541 (login) |
| BN3D-003536 | Cangrejo flexible Fortaleza de arena |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/cangrejo-flexible-fortaleza-de-arena__BN3D-003536.jpg | https://blacknet3d.com/api/library/download/003536 (login) |
| BN3D-003531 | anime No AMS bambu | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/anime-no-ams-bambu__BN3D-003531.jpg | https://blacknet3d.com/api/library/download/003531 (login) |
| BN3D-003529 | Tinkerbell No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/tinkerbell-no-ams__BN3D-003529.jpg | https://blacknet3d.com/api/library/download/003529 (login) |
| BN3D-003527 | Bugs Mafioso No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/bugs-mafioso-no-ams__BN3D-003527.jpg | https://blacknet3d.com/api/library/download/003527 (login) |
| BN3D-003524 | Caja de pañuelos de Shellder pequeña |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/caja-de-panuelos-de-shellder-pequena__BN3D-003524.jpg | https://blacknet3d.com/api/library/download/003524 (login) |
| BN3D-003523 | Caja de bellota con tapa decorativa otoñal para caramelos |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/caja-de-bellota-con-tapa-decorativa-otonal-para-caramelos__BN3D-003523.jpg | https://blacknet3d.com/api/library/download/003523 (login) |
| BN3D-003522 | Cíclope y calavera |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/ciclope-y-calavera__BN3D-003522.jpg | https://blacknet3d.com/api/library/download/003522 (login) |
| BN3D-003521 | Bacon mini |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/bacon-mini__BN3D-003521.jpg | https://blacknet3d.com/api/library/download/003521 (login) |
| BN3D-003518 | My Hero Academy — Pop Step |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/my-hero-academy-pop-step__BN3D-003518.jpg | https://blacknet3d.com/api/library/download/003518 (login) |
| BN3D-003516 | StanderV1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/standerv1__BN3D-003516.jpg | https://blacknet3d.com/api/library/download/003516 (login) |
| BN3D-003515 | Lápiz 3D flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/lapiz-3d-flexi__BN3D-003515.jpg | https://blacknet3d.com/api/library/download/003515 (login) |
| BN3D-003513 | Percheros de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/percheros-de-halloween__BN3D-003513.jpg | https://blacknet3d.com/api/library/download/003513 (login) |
| BN3D-003511 | Gigante Hombre |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/gigante-hombre__BN3D-003511.jpg | https://blacknet3d.com/api/library/download/003511 (login) |
| BN3D-003510 | Samurái de plata |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/samurai-de-plata__BN3D-003510.jpg | https://blacknet3d.com/api/library/download/003510 (login) |
| BN3D-003509 | Doctor Doom — Sorcerer Supreme |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/doctor-doom-sorcerer-supreme__BN3D-003509.jpg | https://blacknet3d.com/api/library/download/003509 (login) |
| BN3D-003507 | Angela |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/angela__BN3D-003507.jpg | https://blacknet3d.com/api/library/download/003507 (login) |
| BN3D-003506 | Balder |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/balder__BN3D-003506.jpg | https://blacknet3d.com/api/library/download/003506 (login) |
| BN3D-003505 | Killmonger |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/killmonger__BN3D-003505.jpg | https://blacknet3d.com/api/library/download/003505 (login) |
| BN3D-003504 | Ultimate Shuri |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/ultimate-shuri__BN3D-003504.jpg | https://blacknet3d.com/api/library/download/003504 (login) |
| BN3D-003503 | Golden Glider |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/golden-glider__BN3D-003503.jpg | https://blacknet3d.com/api/library/download/003503 (login) |
| BN3D-003502 | Mbaku |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/mbaku__BN3D-003502.jpg | https://blacknet3d.com/api/library/download/003502 (login) |
| BN3D-003500 | Death Star Voltorb |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/death-star-voltorb__BN3D-003500.jpg | https://blacknet3d.com/api/library/download/003500 (login) |
| BN3D-003498 | Murciélago Printyboy |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/murcielago-printyboy__BN3D-003498.jpg | https://blacknet3d.com/api/library/download/003498 (login) |
| BN3D-003496 | Printyboy Birbz RubbaDukky |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/printyboy-birbz-rubbadukky__BN3D-003496.jpg | https://blacknet3d.com/api/library/download/003496 (login) |
| BN3D-003495 | 2Pac |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/2pac__BN3D-003495.jpg | https://blacknet3d.com/api/library/download/003495 (login) |
| BN3D-003494 | Ice Cube |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/ice-cube__BN3D-003494.jpg | https://blacknet3d.com/api/library/download/003494 (login) |
| BN3D-003493 | Star Lord SIN AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/star-lord-sin-ams__BN3D-003493.jpg | https://blacknet3d.com/api/library/download/003493 (login) |
| BN3D-003491 | White Ranger Hands of Power |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/white-ranger-hands-of-power__BN3D-003491.jpg | https://blacknet3d.com/api/library/download/003491 (login) |
| BN3D-003488 | Lámpara de pared cara agrietada |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/lampara-de-pared-cara-agrietada__BN3D-003488.jpg | https://blacknet3d.com/api/library/download/003488 (login) |
| BN3D-003487 | Contenedor de hojas de limón mediano |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/contenedor-de-hojas-de-limon-mediano__BN3D-003487.jpg | https://blacknet3d.com/api/library/download/003487 (login) |
| BN3D-003484 | Katana colapsable de Muichiro |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/katana-colapsable-de-muichiro__BN3D-003484.jpg | https://blacknet3d.com/api/library/download/003484 (login) |
| BN3D-003483 | Katana de Mitsuri |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/katana-de-mitsuri__BN3D-003483.jpg | https://blacknet3d.com/api/library/download/003483 (login) |
| BN3D-003480 | Motard VFinal X2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/motard-vfinal-x2__BN3D-003480.jpg | https://blacknet3d.com/api/library/download/003480 (login) |
| BN3D-003479 | Phoenix Ikki Tanuki Figures |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/phoenix-ikki-tanuki-figures__BN3D-003479.jpg | https://blacknet3d.com/api/library/download/003479 (login) |
| BN3D-003477 | StrawberryGirl |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/strawberrygirl__BN3D-003477.jpg | https://blacknet3d.com/api/library/download/003477 (login) |
| BN3D-003476 | GOl GTi |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/gol-gti__BN3D-003476.jpg | https://blacknet3d.com/api/library/download/003476 (login) |
| BN3D-003473 | Casco de Godzilla |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/casco-de-godzilla__BN3D-003473.jpg | https://blacknet3d.com/api/library/download/003473 (login) |
| BN3D-003472 | Casa para pájaros |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/casa-para-pajaros__BN3D-003472.jpg | https://blacknet3d.com/api/library/download/003472 (login) |
| BN3D-003471 | Dragon's Ambush Katana |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/dragon-s-ambush-katana__BN3D-003471.jpg | https://blacknet3d.com/api/library/download/003471 (login) |
| BN3D-003470 | Claw of the Wyrm Karambit |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/claw-of-the-wyrm-karambit__BN3D-003470.jpg | https://blacknet3d.com/api/library/download/003470 (login) |
| BN3D-003469 | Claw of Steel Karambit |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/claw-of-steel-karambit__BN3D-003469.jpg | https://blacknet3d.com/api/library/download/003469 (login) |
| BN3D-003468 | Antyferno |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/antyferno__BN3D-003468.jpg | https://blacknet3d.com/api/library/download/003468 (login) |
| BN3D-003467 | Soporte de espada para Switch Lite |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/soporte-de-espada-para-switch-lite__BN3D-003467.jpg | https://blacknet3d.com/api/library/download/003467 (login) |
| BN3D-003466 | Rocket Dock Switch |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/rocket-dock-switch__BN3D-003466.jpg | https://blacknet3d.com/api/library/download/003466 (login) |
| BN3D-003462 | Tanque TIGER-I Ver2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/tanque-tiger-i-ver2__BN3D-003462.jpg | https://blacknet3d.com/api/library/download/003462 (login) |
| BN3D-003455 | Hombre lobo Urban Terrors |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/hombre-lobo-urban-terrors__BN3D-003455.jpg | https://blacknet3d.com/api/library/download/003455 (login) |
| BN3D-003454 | Urban Terrors Vampiro |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/urban-terrors-vampiro__BN3D-003454.jpg | https://blacknet3d.com/api/library/download/003454 (login) |
| BN3D-003453 | Urban Terrors Grim |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/urban-terrors-grim__BN3D-003453.jpg | https://blacknet3d.com/api/library/download/003453 (login) |
| BN3D-003452 | Urban Terrors Frankie |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/urban-terrors-frankie__BN3D-003452.jpg | https://blacknet3d.com/api/library/download/003452 (login) |
| BN3D-003451 | Mr Monster |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/mr-monster__BN3D-003451.jpg | https://blacknet3d.com/api/library/download/003451 (login) |
| BN3D-003449 | Wile E. Coyote tejido chibi fan art multipiezas | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/wile-e-coyote-tejido-chibi-fan-art-multipiezas__BN3D-003449.jpg | https://blacknet3d.com/api/library/download/003449 (login) |
| BN3D-003446 | Display Book Nook Pennywise |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/display-book-nook-pennywise__BN3D-003446.jpg | https://blacknet3d.com/api/library/download/003446 (login) |
| BN3D-003444 | Hagen de Merak |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/hagen-de-merak__BN3D-003444.jpg | https://blacknet3d.com/api/library/download/003444 (login) |
| BN3D-003442 | Billy the Doll Jigsaw |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/billy-the-doll-jigsaw__BN3D-003442.jpg | https://blacknet3d.com/api/library/download/003442 (login) |
| BN3D-003441 | Hollow Knight Phantom |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/hollow-knight-phantom__BN3D-003441.jpg | https://blacknet3d.com/api/library/download/003441 (login) |
| BN3D-003440 | Kon Bleach |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/kon-bleach__BN3D-003440.jpg | https://blacknet3d.com/api/library/download/003440 (login) |
| BN3D-003431 | Perfect Cell |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/perfect-cell__BN3D-003431.jpg | https://blacknet3d.com/api/library/download/003431 (login) |
| BN3D-003420 | XXXTentacion BAMBU |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/xxxtentacion-bambu__BN3D-003420.jpg | https://blacknet3d.com/api/library/download/003420 (login) |
| BN3D-003419 | Billy the Puppet |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/billy-the-puppet__BN3D-003419.jpg | https://blacknet3d.com/api/library/download/003419 (login) |
| BN3D-003417 | Leatherface enfadado |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/leatherface-enfadado__BN3D-003417.jpg | https://blacknet3d.com/api/library/download/003417 (login) |
| BN3D-003416 | Grumpy Jason |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/grumpy-jason__BN3D-003416.jpg | https://blacknet3d.com/api/library/download/003416 (login) |
| BN3D-003410 | Luna Regular |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/luna-regular__BN3D-003410.jpg | https://blacknet3d.com/api/library/download/003410 (login) |
| BN3D-003409 | Pez payaso tejido |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/pez-payaso-tejido__BN3D-003409.jpg | https://blacknet3d.com/api/library/download/003409 (login) |
| BN3D-003407 | Marvin el Marciano edición Peaky Blinders fan art |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/marvin-el-marciano-edicion-peaky-blinders-fan-art__BN3D-003407.jpg | https://blacknet3d.com/api/library/download/003407 (login) |
| BN3D-003406 | Coyote multipart sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/coyote-multipart-sin-ams__BN3D-003406.jpg | https://blacknet3d.com/api/library/download/003406 (login) |
| BN3D-003405 | MrBeast |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/mrbeast__BN3D-003405.jpg | https://blacknet3d.com/api/library/download/003405 (login) |
| BN3D-003403 | Mike listo para corte normal sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/mike-listo-para-corte-normal-sin-ams__BN3D-003403.jpg | https://blacknet3d.com/api/library/download/003403 (login) |
| BN3D-003400 | Eminem |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/eminem__BN3D-003400.jpg | https://blacknet3d.com/api/library/download/003400 (login) |
| BN3D-003398 | Goofy gangster – edición clásica 1930 / No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/goofy-gangster-edicion-clasica-1930-no-ams__BN3D-003398.jpg | https://blacknet3d.com/api/library/download/003398 (login) |
| BN3D-003397 | Kimono de jiujitsu |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/kimono-de-jiujitsu__BN3D-003397.jpg | https://blacknet3d.com/api/library/download/003397 (login) |
| BN3D-003396 | Trofeo de jiu jitsu |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/trofeo-de-jiu-jitsu__BN3D-003396.jpg | https://blacknet3d.com/api/library/download/003396 (login) |
| BN3D-003395 | Prensa para hamburguesa 110x25 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/prensa-para-hamburguesa-110x25__BN3D-003395.jpg | https://blacknet3d.com/api/library/download/003395 (login) |
| BN3D-003392 | Drácula Hotel Transylvania edición, el maestro del hotel |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/dracula-hotel-transylvania-edicion-el-maestro-del-hotel__BN3D-003392.jpg | https://blacknet3d.com/api/library/download/003392 (login) |
| BN3D-003391 | Daffy Duck x Dexter Morgan — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/daffy-duck-x-dexter-morgan-sin-ams__BN3D-003391.jpg | https://blacknet3d.com/api/library/download/003391 (login) |
| BN3D-003389 | IRON DUCK |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/iron-duck__BN3D-003389.jpg | https://blacknet3d.com/api/library/download/003389 (login) |
| BN3D-003382 | Chibi Zekrom |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/chibi-zekrom__BN3D-003382.jpg | https://blacknet3d.com/api/library/download/003382 (login) |
| BN3D-003381 | Chibi Treecko |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/chibi-treecko__BN3D-003381.jpg | https://blacknet3d.com/api/library/download/003381 (login) |
| BN3D-003380 | Chibi Turtwig |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/chibi-turtwig__BN3D-003380.jpg | https://blacknet3d.com/api/library/download/003380 (login) |
| BN3D-003379 | Chibi Tepig |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/chibi-tepig__BN3D-003379.jpg | https://blacknet3d.com/api/library/download/003379 (login) |
| BN3D-003373 | Master Splinter Fan Art 28 cm |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/master-splinter-fan-art-28-cm__BN3D-003373.jpg | https://blacknet3d.com/api/library/download/003373 (login) |
| BN3D-003371 | Juri en pijama |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/juri-en-pijama__BN3D-003371.jpg | https://blacknet3d.com/api/library/download/003371 (login) |
| BN3D-003367 | Desafío de bucle |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/desafio-de-bucle__BN3D-003367.jpg | https://blacknet3d.com/api/library/download/003367 (login) |
| BN3D-003365 | Taz vibes urbanas Fan Art |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/taz-vibes-urbanas-fan-art__BN3D-003365.jpg | https://blacknet3d.com/api/library/download/003365 (login) |
| BN3D-003363 | Tiny Batula Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/tiny-batula-flexi__BN3D-003363.jpg | https://blacknet3d.com/api/library/download/003363 (login) |
| BN3D-003362 | Cute Dracula Cabeza de calabaza espeluznante |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cute-dracula-cabeza-de-calabaza-espeluznante__BN3D-003362.jpg | https://blacknet3d.com/api/library/download/003362 (login) |
| BN3D-003355 | Llavero de calabaza espeluznante |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-de-calabaza-espeluznante__BN3D-003355.jpg | https://blacknet3d.com/api/library/download/003355 (login) |
| BN3D-003351 | Bandeja de garra de monstruo |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/bandeja-de-garra-de-monstruo__BN3D-003351.jpg | https://blacknet3d.com/api/library/download/003351 (login) |
| BN3D-003350 | Monstruo articulado |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/monstruo-articulado__BN3D-003350.jpg | https://blacknet3d.com/api/library/download/003350 (login) |
| BN3D-003349 | Frankenstein Buddy |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/frankenstein-buddy__BN3D-003349.jpg | https://blacknet3d.com/api/library/download/003349 (login) |
| BN3D-003348 | La momia con el ataúd |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/la-momia-con-el-ataud__BN3D-003348.jpg | https://blacknet3d.com/api/library/download/003348 (login) |
| BN3D-003347 | Soporte para pared de calavera gritando |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/soporte-para-pared-de-calavera-gritando__BN3D-003347.jpg | https://blacknet3d.com/api/library/download/003347 (login) |
| BN3D-003346 | HG Wells — El hombre invisible |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/hg-wells-el-hombre-invisible__BN3D-003346.jpg | https://blacknet3d.com/api/library/download/003346 (login) |
| BN3D-003343 | Cráneo Thing |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/craneo-thing__BN3D-003343.jpg | https://blacknet3d.com/api/library/download/003343 (login) |
| BN3D-003342 | Boo Off Ghost |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/boo-off-ghost__BN3D-003342.jpg | https://blacknet3d.com/api/library/download/003342 (login) |
| BN3D-003341 | Jack Skellington articulado y llavero |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/jack-skellington-articulado-y-llavero__BN3D-003341.jpg | https://blacknet3d.com/api/library/download/003341 (login) |
| BN3D-003339 | Freddy Krueger |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/freddy-krueger__BN3D-003339.jpg | https://blacknet3d.com/api/library/download/003339 (login) |
| BN3D-003338 | Flexi WereWolf |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/flexi-werewolf__BN3D-003338.jpg | https://blacknet3d.com/api/library/download/003338 (login) |
| BN3D-003337 | Vampiro Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/vampiro-flexi__BN3D-003337.jpg | https://blacknet3d.com/api/library/download/003337 (login) |
| BN3D-003336 | Tortuga de Halloween Mike Meyers |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/tortuga-de-halloween-mike-meyers__BN3D-003336.jpg | https://blacknet3d.com/api/library/download/003336 (login) |
| BN3D-003335 | Halloween Turtle Zombie |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/halloween-turtle-zombie__BN3D-003335.jpg | https://blacknet3d.com/api/library/download/003335 (login) |
| BN3D-003334 | Drácula articulado |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/dracula-articulado__BN3D-003334.jpg | https://blacknet3d.com/api/library/download/003334 (login) |
| BN3D-003333 | Petit Ghost |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/petit-ghost__BN3D-003333.jpg | https://blacknet3d.com/api/library/download/003333 (login) |
| BN3D-003330 | Grim Reader — Estatua de segador encapuchado leyendo un libro |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/grim-reader-estatua-de-segador-encapuchado-leyendo-un-libro__BN3D-003330.jpg | https://blacknet3d.com/api/library/download/003330 (login) |
| BN3D-003328 | Hebilla para cabello de calavera |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/hebilla-para-cabello-de-calavera__BN3D-003328.jpg | https://blacknet3d.com/api/library/download/003328 (login) |
| BN3D-003325 | Porta velas esqueleto Print in Place decorativo |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/porta-velas-esqueleto-print-in-place-decorativo__BN3D-003325.jpg | https://blacknet3d.com/api/library/download/003325 (login) |
| BN3D-003324 | Soporte para botella esqueleto |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/soporte-para-botella-esqueleto__BN3D-003324.jpg | https://blacknet3d.com/api/library/download/003324 (login) |
| BN3D-003322 | Caneca Vampiro |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/caneca-vampiro__BN3D-003322.jpg | https://blacknet3d.com/api/library/download/003322 (login) |
| BN3D-003320 | Dedo de hueso |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/dedo-de-hueso__BN3D-003320.jpg | https://blacknet3d.com/api/library/download/003320 (login) |
| BN3D-003318 | Cráneo humano de reptil para decoración de enriquecimiento araña |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/craneo-humano-de-reptil-para-decoracion-de-enriquecimiento-arana__BN3D-003318.jpg | https://blacknet3d.com/api/library/download/003318 (login) |
| BN3D-003310 | Candelabro LED de mano de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/candelabro-led-de-mano-de-halloween__BN3D-003310.jpg | https://blacknet3d.com/api/library/download/003310 (login) |
| BN3D-003307 | Pawpular Cauldron Carriers |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/pawpular-cauldron-carriers__BN3D-003307.jpg | https://blacknet3d.com/api/library/download/003307 (login) |
| BN3D-003306 | Tortuga de Halloween Annabelle |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/tortuga-de-halloween-annabelle__BN3D-003306.jpg | https://blacknet3d.com/api/library/download/003306 (login) |
| BN3D-003305 | Pawpular Crypt Clickers |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/pawpular-crypt-clickers__BN3D-003305.jpg | https://blacknet3d.com/api/library/download/003305 (login) |
| BN3D-003302 | Leatherface con motosierra mini |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/leatherface-con-motosierra-mini__BN3D-003302.jpg | https://blacknet3d.com/api/library/download/003302 (login) |
| BN3D-003301 | Annabelle Vunk Mini |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/annabelle-vunk-mini__BN3D-003301.jpg | https://blacknet3d.com/api/library/download/003301 (login) |
| BN3D-003300 | Beetlejuice Vunk Mini |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/beetlejuice-vunk-mini__BN3D-003300.jpg | https://blacknet3d.com/api/library/download/003300 (login) |
| BN3D-003299 | Pawpular- Pumpkin Patch |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/pawpular-pumpkin-patch__BN3D-003299.jpg | https://blacknet3d.com/api/library/download/003299 (login) |
| BN3D-003298 | Artículos de bruja |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/articulos-de-bruja__BN3D-003298.jpg | https://blacknet3d.com/api/library/download/003298 (login) |
| BN3D-003297 | Pumpkin Poppers |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/pumpkin-poppers__BN3D-003297.jpg | https://blacknet3d.com/api/library/download/003297 (login) |
| BN3D-003294 | Tralalero Tralala Halloween 02 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/tralalero-tralala-halloween-02__BN3D-003294.jpg | https://blacknet3d.com/api/library/download/003294 (login) |
| BN3D-003293 | Skeleton Jack |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/skeleton-jack__BN3D-003293.jpg | https://blacknet3d.com/api/library/download/003293 (login) |
| BN3D-003292 | Bol de dulces espeluznante |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/bol-de-dulces-espeluznante__BN3D-003292.jpg | https://blacknet3d.com/api/library/download/003292 (login) |
| BN3D-003288 | Psylocke Breezy Butterfly |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/psylocke-breezy-butterfly__BN3D-003288.jpg | https://blacknet3d.com/api/library/download/003288 (login) |
| BN3D-003286 | Dinosaurio flexy steg con patas más fuertes |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/dinosaurio-flexy-steg-con-patas-mas-fuertes__BN3D-003286.jpg | https://blacknet3d.com/api/library/download/003286 (login) |
| BN3D-003285 | Tarántula articulada |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/tarantula-articulada__BN3D-003285.jpg | https://blacknet3d.com/api/library/download/003285 (login) |
| BN3D-003284 | Caja para batería 18650 con tapa a presión |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/caja-para-bateria-18650-con-tapa-a-presion__BN3D-003284.jpg | https://blacknet3d.com/api/library/download/003284 (login) |
| BN3D-003282 | Lara Croft Busto |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/lara-croft-busto__BN3D-003282.jpg | https://blacknet3d.com/api/library/download/003282 (login) |
| BN3D-003281 | Medusa busto |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/medusa-busto__BN3D-003281.jpg | https://blacknet3d.com/api/library/download/003281 (login) |
| BN3D-003280 | Peter Pan — Campanita |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/peter-pan-campanita__BN3D-003280.jpg | https://blacknet3d.com/api/library/download/003280 (login) |
| BN3D-003277 | Predator fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/predator-fan-art-no-ams-multiparts__BN3D-003277.jpg | https://blacknet3d.com/api/library/download/003277 (login) |
| BN3D-003276 | Decomaster — Ace Fan Art |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/decomaster-ace-fan-art__BN3D-003276.jpg | https://blacknet3d.com/api/library/download/003276 (login) |
| BN3D-003274 | Kit de higiene completo: oso y mariposa |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/kit-de-higiene-completo-oso-y-mariposa__BN3D-003274.jpg | https://blacknet3d.com/api/library/download/003274 (login) |
| BN3D-003273 | Caja para toallitas húmedas de aspecto limpio y fácil de usar |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/caja-para-toallitas-humedas-de-aspecto-limpio-y-facil-de-usar__BN3D-003273.jpg | https://blacknet3d.com/api/library/download/003273 (login) |
| BN3D-003270 | Frasco de caramelos corazones |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/frasco-de-caramelos-corazones__BN3D-003270.jpg | https://blacknet3d.com/api/library/download/003270 (login) |
| BN3D-003266 | Libro de almacenamiento secreto edición hada |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/libro-de-almacenamiento-secreto-edicion-hada__BN3D-003266.jpg | https://blacknet3d.com/api/library/download/003266 (login) |
| BN3D-003265 | Contenedores apilables de observación v6 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/contenedores-apilables-de-observacion-v6__BN3D-003265.jpg | https://blacknet3d.com/api/library/download/003265 (login) |
| BN3D-003264 | Caja Gameboy inspirada en torre medieval para juegos |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/caja-gameboy-inspirada-en-torre-medieval-para-juegos__BN3D-003264.jpg | https://blacknet3d.com/api/library/download/003264 (login) |
| BN3D-003259 | Proyecto telaraña y araña |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/proyecto-telarana-y-arana__BN3D-003259.jpg | https://blacknet3d.com/api/library/download/003259 (login) |
| BN3D-003256 | Tazón con telaraña |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/tazon-con-telarana__BN3D-003256.jpg | https://blacknet3d.com/api/library/download/003256 (login) |
| BN3D-003255 | Soporte para teléfono y bandeja para gafas |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/soporte-para-telefono-y-bandeja-para-gafas__BN3D-003255.jpg | https://blacknet3d.com/api/library/download/003255 (login) |
| BN3D-003253 | CLIPS |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/clips__BN3D-003253.jpg | https://blacknet3d.com/api/library/download/003253 (login) |
| BN3D-003249 | Jerry Shelby fan art |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/jerry-shelby-fan-art__BN3D-003249.jpg | https://blacknet3d.com/api/library/download/003249 (login) |
| BN3D-003247 | caswuet qaswuet organizire |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/caswuet-qaswuet-organizire__BN3D-003247.jpg | https://blacknet3d.com/api/library/download/003247 (login) |
| BN3D-003246 | Proyecto de portarrollos sin logo |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/proyecto-de-portarrollos-sin-logo__BN3D-003246.jpg | https://blacknet3d.com/api/library/download/003246 (login) |
| BN3D-003245 | Figura mini articulada de esqueleto pirata |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/figura-mini-articulada-de-esqueleto-pirata__BN3D-003245.jpg | https://blacknet3d.com/api/library/download/003245 (login) |
| BN3D-003241 | Demonio de la enciclopedia de chicas monstruo |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/demonio-de-la-enciclopedia-de-chicas-monstruo__BN3D-003241.jpg | https://blacknet3d.com/api/library/download/003241 (login) |
| BN3D-003235 | Figura de Panty Anarchy |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/figura-de-panty-anarchy__BN3D-003235.jpg | https://blacknet3d.com/api/library/download/003235 (login) |
| BN3D-003230 | Soporte para celular GTR |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/soporte-para-celular-gtr__BN3D-003230.jpg | https://blacknet3d.com/api/library/download/003230 (login) |
| BN3D-003229 | All American Bombshell |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/all-american-bombshell__BN3D-003229.jpg | https://blacknet3d.com/api/library/download/003229 (login) |
| BN3D-003224 | Vin Disel |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/vin-disel__BN3D-003224.jpg | https://blacknet3d.com/api/library/download/003224 (login) |
| BN3D-003223 | Super Minion — Minion x Super Hombre |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/super-minion-minion-x-super-hombre__BN3D-003223.jpg | https://blacknet3d.com/api/library/download/003223 (login) |
| BN3D-003218 | Android 18 Urban Vibes |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/android-18-urban-vibes__BN3D-003218.jpg | https://blacknet3d.com/api/library/download/003218 (login) |
| BN3D-003214 | Mini Escorpión |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/mini-escorpion__BN3D-003214.jpg | https://blacknet3d.com/api/library/download/003214 (login) |
| BN3D-003213 | Mini Sub Zero |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/mini-sub-zero__BN3D-003213.jpg | https://blacknet3d.com/api/library/download/003213 (login) |
| BN3D-003212 | Shao Kahn Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/shao-kahn-chibi__BN3D-003212.jpg | https://blacknet3d.com/api/library/download/003212 (login) |
| BN3D-003210 | Sub-Zero Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/sub-zero-chibi__BN3D-003210.jpg | https://blacknet3d.com/api/library/download/003210 (login) |
| BN3D-003209 | Scorpion Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/scorpion-chibi__BN3D-003209.jpg | https://blacknet3d.com/api/library/download/003209 (login) |
| BN3D-003208 | Estatua de Kitana — Mortal Kombat |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/estatua-de-kitana-mortal-kombat__BN3D-003208.jpg | https://blacknet3d.com/api/library/download/003208 (login) |
| BN3D-003203 | Kikyo (Classroom of the Elite) |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/kikyo-classroom-of-the-elite__BN3D-003203.jpg | https://blacknet3d.com/api/library/download/003203 (login) |
| BN3D-003202 | Mecha King Kong |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/mecha-king-kong__BN3D-003202.jpg | https://blacknet3d.com/api/library/download/003202 (login) |
| BN3D-003201 | Kratos Zeus |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/kratos-zeus__BN3D-003201.jpg | https://blacknet3d.com/api/library/download/003201 (login) |
| BN3D-003200 | Seiya y Pegaso |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/seiya-y-pegaso__BN3D-003200.jpg | https://blacknet3d.com/api/library/download/003200 (login) |
| BN3D-003199 | Modelo conceptual de pistola Rail |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/modelo-conceptual-de-pistola-rail__BN3D-003199.jpg | https://blacknet3d.com/api/library/download/003199 (login) |
| BN3D-003198 | Cyberpunk 2077 Militech Saratoga M221 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cyberpunk-2077-militech-saratoga-m221__BN3D-003198.jpg | https://blacknet3d.com/api/library/download/003198 (login) |
| BN3D-003197 | P2020 de Apex Legends |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/p2020-de-apex-legends__BN3D-003197.jpg | https://blacknet3d.com/api/library/download/003197 (login) |
| BN3D-003196 | Pistola Automática RE-45 de Apex Legends |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/pistola-automatica-re-45-de-apex-legends__BN3D-003196.jpg | https://blacknet3d.com/api/library/download/003196 (login) |
| BN3D-003195 | Cyberpunk 2077 Militech Vindicator Funcional |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cyberpunk-2077-militech-vindicator-funcional__BN3D-003195.jpg | https://blacknet3d.com/api/library/download/003195 (login) |
| BN3D-003194 | Cyberpunk 2077 Malorian Overture — Edición Especial |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cyberpunk-2077-malorian-overture-edicion-especial__BN3D-003194.jpg | https://blacknet3d.com/api/library/download/003194 (login) |
| BN3D-003193 | Cyberpunk 2077 Malorian Overture — Edición Especial |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cyberpunk-2077-malorian-overture-edicion-especial__BN3D-003193.jpg | https://blacknet3d.com/api/library/download/003193 (login) |
| BN3D-003192 | Resident Evil SG-09 R |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/resident-evil-sg-09-r__BN3D-003192.jpg | https://blacknet3d.com/api/library/download/003192 (login) |
| BN3D-003191 | Cyberpunk 2077 Malorian 3516 (Johnny Silverhand) |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cyberpunk-2077-malorian-3516-johnny-silverhand__BN3D-003191.jpg | https://blacknet3d.com/api/library/download/003191 (login) |
| BN3D-003190 | Resident Evil – Beretta 92F Samurai Edge |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/resident-evil-beretta-92f-samurai-edge__BN3D-003190.jpg | https://blacknet3d.com/api/library/download/003190 (login) |
| BN3D-003189 | Resident Evil – Beretta 92F Samurai Edge de Wesker |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/resident-evil-beretta-92f-samurai-edge-de-wesker__BN3D-003189.jpg | https://blacknet3d.com/api/library/download/003189 (login) |
| BN3D-003188 | Resident Evil 2 — Desert Eagle 50AE Lightning Hawk |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/resident-evil-2-desert-eagle-50ae-lightning-hawk__BN3D-003188.jpg | https://blacknet3d.com/api/library/download/003188 (login) |
| BN3D-003187 | Resident Evil 2 — Desert Eagle Lightning Hawk Mod |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/resident-evil-2-desert-eagle-lightning-hawk-mod__BN3D-003187.jpg | https://blacknet3d.com/api/library/download/003187 (login) |
| BN3D-003186 | Resident Evil – Magnum do Barry Serpiente de Plata |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/resident-evil-magnum-do-barry-serpiente-de-plata__BN3D-003186.jpg | https://blacknet3d.com/api/library/download/003186 (login) |
| BN3D-003185 | Resident Evil – Samurai Edge — Barry Burton |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/resident-evil-samurai-edge-barry-burton__BN3D-003185.jpg | https://blacknet3d.com/api/library/download/003185 (login) |
| BN3D-003184 | Cyberpunk 2077 – Arasaka HJKE-11 Yukimura Skippy |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cyberpunk-2077-arasaka-hjke-11-yukimura-skippy__BN3D-003184.jpg | https://blacknet3d.com/api/library/download/003184 (login) |
| BN3D-003183 | Resident Evil – Requiem |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/resident-evil-requiem__BN3D-003183.jpg | https://blacknet3d.com/api/library/download/003183 (login) |
| BN3D-003182 | Resident Evil 4 Handcannon — Kit de Montaje Completo |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/resident-evil-4-handcannon-kit-de-montaje-completo__BN3D-003182.jpg | https://blacknet3d.com/api/library/download/003182 (login) |
| BN3D-003181 | Resident Evil — Requiem |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/resident-evil-requiem__BN3D-003181.jpg | https://blacknet3d.com/api/library/download/003181 (login) |
| BN3D-003180 | RE-45 Autopistola de Apex Legends y Titanfall |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/re-45-autopistola-de-apex-legends-y-titanfall__BN3D-003180.jpg | https://blacknet3d.com/api/library/download/003180 (login) |
| BN3D-003179 | Killer 7 Magnum de Resident Evil 4 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/killer-7-magnum-de-resident-evil-4__BN3D-003179.jpg | https://blacknet3d.com/api/library/download/003179 (login) |
| BN3D-003168 | Mike Tyson |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/mike-tyson__BN3D-003168.jpg | https://blacknet3d.com/api/library/download/003168 (login) |
| BN3D-003167 | Sasuke |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/sasuke__BN3D-003167.jpg | https://blacknet3d.com/api/library/download/003167 (login) |
| BN3D-003166 | Póster mini |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/poster-mini__BN3D-003166.jpg | https://blacknet3d.com/api/library/download/003166 (login) |
| BN3D-003164 | Corona con corazón de Año Nuevo |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/corona-con-corazon-de-ano-nuevo__BN3D-003164.jpg | https://blacknet3d.com/api/library/download/003164 (login) |
| BN3D-003163 | Galo Final |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/galo-final__BN3D-003163.jpg | https://blacknet3d.com/api/library/download/003163 (login) |
| BN3D-003162 | Frei Galvão |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/frei-galvao__BN3D-003162.jpg | https://blacknet3d.com/api/library/download/003162 (login) |
| BN3D-003161 | Flexi Garfield |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/flexi-garfield__BN3D-003161.jpg | https://blacknet3d.com/api/library/download/003161 (login) |
| BN3D-003160 | Finder Guy |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/finder-guy__BN3D-003160.jpg | https://blacknet3d.com/api/library/download/003160 (login) |
| BN3D-003159 | Fcat Final |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/fcat-final__BN3D-003159.jpg | https://blacknet3d.com/api/library/download/003159 (login) |
| BN3D-003158 | Enfermero |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/enfermero__BN3D-003158.jpg | https://blacknet3d.com/api/library/download/003158 (login) |
| BN3D-003157 | Einstein |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/einstein__BN3D-003157.jpg | https://blacknet3d.com/api/library/download/003157 (login) |
| BN3D-003156 | Águila 4 colores |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/aguila-4-colores__BN3D-003156.jpg | https://blacknet3d.com/api/library/download/003156 (login) |
| BN3D-003153 | Dr. Simi Final |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/dr-simi-final__BN3D-003153.jpg | https://blacknet3d.com/api/library/download/003153 (login) |
| BN3D-003152 | Demorgon de Strange Things |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/demorgon-de-strange-things__BN3D-003152.jpg | https://blacknet3d.com/api/library/download/003152 (login) |
| BN3D-003151 | Darwin |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/darwin__BN3D-003151.jpg | https://blacknet3d.com/api/library/download/003151 (login) |
| BN3D-003150 | Dakuma |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/dakuma__BN3D-003150.jpg | https://blacknet3d.com/api/library/download/003150 (login) |
| BN3D-003148 | Bts Singer |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/bts-singer__BN3D-003148.jpg | https://blacknet3d.com/api/library/download/003148 (login) |
| BN3D-003147 | Smurf Fútbol — Selección de Portugal |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/smurf-futbol-seleccion-de-portugal__BN3D-003147.jpg | https://blacknet3d.com/api/library/download/003147 (login) |
| BN3D-003146 | Smurf Easter |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/smurf-easter__BN3D-003146.jpg | https://blacknet3d.com/api/library/download/003146 (login) |
| BN3D-003144 | Satoru Partes |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/satoru-partes__BN3D-003144.jpg | https://blacknet3d.com/api/library/download/003144 (login) |
| BN3D-003142 | Salsicha Final |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/salsicha-final__BN3D-003142.jpg | https://blacknet3d.com/api/library/download/003142 (login) |
| BN3D-003140 | Rumi |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/rumi__BN3D-003140.jpg | https://blacknet3d.com/api/library/download/003140 (login) |
| BN3D-003137 | Asterix Gangsta — Asterix e Obelix |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/asterix-gangsta-asterix-e-obelix__BN3D-003137.jpg | https://blacknet3d.com/api/library/download/003137 (login) |
| BN3D-003135 | Angry Birds — Pájaro de Hielo |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/angry-birds-pajaro-de-hielo__BN3D-003135.jpg | https://blacknet3d.com/api/library/download/003135 (login) |
| BN3D-003134 | Angry Birds — Cerdo |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/angry-birds-cerdo__BN3D-003134.jpg | https://blacknet3d.com/api/library/download/003134 (login) |
| BN3D-003133 | Angry Birds — Chuck |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/angry-birds-chuck__BN3D-003133.jpg | https://blacknet3d.com/api/library/download/003133 (login) |
| BN3D-003132 | Angry Birds — Bomb Black |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/angry-birds-bomb-black__BN3D-003132.jpg | https://blacknet3d.com/api/library/download/003132 (login) |
| BN3D-003131 | Angry Birds — Azul |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/angry-birds-azul__BN3D-003131.jpg | https://blacknet3d.com/api/library/download/003131 (login) |
| BN3D-003130 | Angry Birds |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/angry-birds__BN3D-003130.jpg | https://blacknet3d.com/api/library/download/003130 (login) |
| BN3D-003128 | Trump |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/trump__BN3D-003128.jpg | https://blacknet3d.com/api/library/download/003128 (login) |
| BN3D-003127 | Aladdin, el príncipe de los ladrones |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/aladdin-el-principe-de-los-ladrones__BN3D-003127.jpg | https://blacknet3d.com/api/library/download/003127 (login) |
| BN3D-003126 | Maceta de tejido grueso 70-100-130-170 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/maceta-de-tejido-grueso-70-100-130-170__BN3D-003126.jpg | https://blacknet3d.com/api/library/download/003126 (login) |
| BN3D-003121 | Cereal Clicker — Simple |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cereal-clicker-simple__BN3D-003121.jpg | https://blacknet3d.com/api/library/download/003121 (login) |
| BN3D-003120 | Soporte ajustable para reloj |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/soporte-ajustable-para-reloj__BN3D-003120.jpg | https://blacknet3d.com/api/library/download/003120 (login) |
| BN3D-003119 | Fantasma de café |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/fantasma-de-cafe__BN3D-003119.jpg | https://blacknet3d.com/api/library/download/003119 (login) |
| BN3D-003118 | Richard |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/richard__BN3D-003118.jpg | https://blacknet3d.com/api/library/download/003118 (login) |
| BN3D-003117 | Punch Tail |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/punch-tail__BN3D-003117.jpg | https://blacknet3d.com/api/library/download/003117 (login) |
| BN3D-003116 | Pocoyo |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/pocoyo__BN3D-003116.jpg | https://blacknet3d.com/api/library/download/003116 (login) |
| BN3D-003114 | Cerdo mini Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cerdo-mini-flexi__BN3D-003114.jpg | https://blacknet3d.com/api/library/download/003114 (login) |
| BN3D-003113 | Peter Pan |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/peter-pan__BN3D-003113.jpg | https://blacknet3d.com/api/library/download/003113 (login) |
| BN3D-003112 | Panda Final |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/panda-final__BN3D-003112.jpg | https://blacknet3d.com/api/library/download/003112 (login) |
| BN3D-003111 | Padre Pio |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/padre-pio__BN3D-003111.jpg | https://blacknet3d.com/api/library/download/003111 (login) |
| BN3D-003110 | Olaf Final |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/olaf-final__BN3D-003110.jpg | https://blacknet3d.com/api/library/download/003110 (login) |
| BN3D-003107 | Monstro das Bolachas |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/monstro-das-bolachas__BN3D-003107.jpg | https://blacknet3d.com/api/library/download/003107 (login) |
| BN3D-003106 | Minion 4 colores |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/minion-4-colores__BN3D-003106.jpg | https://blacknet3d.com/api/library/download/003106 (login) |
| BN3D-003101 | Mafalda |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/mafalda__BN3D-003101.jpg | https://blacknet3d.com/api/library/download/003101 (login) |
| BN3D-003099 | Soldado del amor |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/soldado-del-amor__BN3D-003099.jpg | https://blacknet3d.com/api/library/download/003099 (login) |
| BN3D-003098 | El Principito |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/el-principito__BN3D-003098.jpg | https://blacknet3d.com/api/library/download/003098 (login) |
| BN3D-003097 | Juan Carlos Bodoque |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/juan-carlos-bodoque__BN3D-003097.jpg | https://blacknet3d.com/api/library/download/003097 (login) |
| BN3D-003096 | Jimin BTS |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/jimin-bts__BN3D-003096.jpg | https://blacknet3d.com/api/library/download/003096 (login) |
| BN3D-003095 | Jesús |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/jesus__BN3D-003095.jpg | https://blacknet3d.com/api/library/download/003095 (login) |
| BN3D-003092 | Corgi Final |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/corgi-final__BN3D-003092.jpg | https://blacknet3d.com/api/library/download/003092 (login) |
| BN3D-003091 | Condorito |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/condorito__BN3D-003091.jpg | https://blacknet3d.com/api/library/download/003091 (login) |
| BN3D-003090 | Choso Mw de 4 colores |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/choso-mw-de-4-colores__BN3D-003090.jpg | https://blacknet3d.com/api/library/download/003090 (login) |
| BN3D-003089 | Chicken Jockey Final |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/chicken-jockey-final__BN3D-003089.jpg | https://blacknet3d.com/api/library/download/003089 (login) |
| BN3D-003085 | Bingo |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/bingo__BN3D-003085.jpg | https://blacknet3d.com/api/library/download/003085 (login) |
| BN3D-003083 | Axolote |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/axolote__BN3D-003083.jpg | https://blacknet3d.com/api/library/download/003083 (login) |
| BN3D-003082 | Astro Bot |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/astro-bot__BN3D-003082.jpg | https://blacknet3d.com/api/library/download/003082 (login) |
| BN3D-003081 | Ángel |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/angel__BN3D-003081.jpg | https://blacknet3d.com/api/library/download/003081 (login) |
| BN3D-003079 | Hoppers |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/hoppers__BN3D-003079.jpg | https://blacknet3d.com/api/library/download/003079 (login) |
| BN3D-003077 | Corazón |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/corazon__BN3D-003077.jpg | https://blacknet3d.com/api/library/download/003077 (login) |
| BN3D-003075 | Grover |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/grover__BN3D-003075.jpg | https://blacknet3d.com/api/library/download/003075 (login) |
| BN3D-003073 | Grinch de Pascua |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/grinch-de-pascua__BN3D-003073.jpg | https://blacknet3d.com/api/library/download/003073 (login) |
| BN3D-003072 | Cabra |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cabra__BN3D-003072.jpg | https://blacknet3d.com/api/library/download/003072 (login) |
| BN3D-003071 | Ghandi |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/ghandi__BN3D-003071.jpg | https://blacknet3d.com/api/library/download/003071 (login) |
| BN3D-003070 | Piezas de pastor alemán |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/piezas-de-pastor-aleman__BN3D-003070.jpg | https://blacknet3d.com/api/library/download/003070 (login) |
| BN3D-003069 | Garfield Smile 4 Colores |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/garfield-smile-4-colores__BN3D-003069.jpg | https://blacknet3d.com/api/library/download/003069 (login) |
| BN3D-003068 | Pato pintado |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/pato-pintado__BN3D-003068.jpg | https://blacknet3d.com/api/library/download/003068 (login) |
| BN3D-003063 | Fanart de Itachi (37 cm de altura) |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/fanart-de-itachi-37-cm-de-altura__BN3D-003063.jpg | https://blacknet3d.com/api/library/download/003063 (login) |
| BN3D-003062 | X-Man Jean |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/x-man-jean__BN3D-003062.jpg | https://blacknet3d.com/api/library/download/003062 (login) |
| BN3D-003061 | Leonardo Cyclops Multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/leonardo-cyclops-multipart__BN3D-003061.jpg | https://blacknet3d.com/api/library/download/003061 (login) |
| BN3D-003055 | Porta llaves GT3 RS Porsche |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/porta-llaves-gt3-rs-porsche__BN3D-003055.jpg | https://blacknet3d.com/api/library/download/003055 (login) |
| BN3D-003052 | Soporte para llaves DeLorean |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/soporte-para-llaves-delorean__BN3D-003052.jpg | https://blacknet3d.com/api/library/download/003052 (login) |
| BN3D-003051 | Tupac |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/tupac__BN3D-003051.jpg | https://blacknet3d.com/api/library/download/003051 (login) |
| BN3D-003049 | Llavero Turquía |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-turquia__BN3D-003049.jpg | https://blacknet3d.com/api/library/download/003049 (login) |
| BN3D-003048 | Llavero Union |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-union__BN3D-003048.jpg | https://blacknet3d.com/api/library/download/003048 (login) |
| BN3D-003047 | Llavero URUGUAY |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-uruguay__BN3D-003047.jpg | https://blacknet3d.com/api/library/download/003047 (login) |
| BN3D-003046 | Llavero USA |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-usa__BN3D-003046.jpg | https://blacknet3d.com/api/library/download/003046 (login) |
| BN3D-003045 | Llavero Venezuela |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-venezuela__BN3D-003045.jpg | https://blacknet3d.com/api/library/download/003045 (login) |
| BN3D-003044 | Llavero Venom |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-venom__BN3D-003044.jpg | https://blacknet3d.com/api/library/download/003044 (login) |
| BN3D-003043 | Llavero Warcraft |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-warcraft__BN3D-003043.jpg | https://blacknet3d.com/api/library/download/003043 (login) |
| BN3D-003042 | Playboy |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/playboy__BN3D-003042.jpg | https://blacknet3d.com/api/library/download/003042 (login) |
| BN3D-003041 | Ryu |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/ryu__BN3D-003041.jpg | https://blacknet3d.com/api/library/download/003041 (login) |
| BN3D-003039 | Mário Multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/mario-multipartes__BN3D-003039.jpg | https://blacknet3d.com/api/library/download/003039 (login) |
| BN3D-003038 | Capitán América fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/capitan-america-fan-art-no-ams-multiparts__BN3D-003038.jpg | https://blacknet3d.com/api/library/download/003038 (login) |
| BN3D-003037 | Jack Skellington fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/jack-skellington-fan-art-no-ams-multiparts__BN3D-003037.jpg | https://blacknet3d.com/api/library/download/003037 (login) |
| BN3D-003036 | Winter Soldier fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/winter-soldier-fan-art-no-ams-multiparts__BN3D-003036.jpg | https://blacknet3d.com/api/library/download/003036 (login) |
| BN3D-003034 | Milo el momia |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/milo-el-momia__BN3D-003034.jpg | https://blacknet3d.com/api/library/download/003034 (login) |
| BN3D-003033 | Sartén, plato y espátula monocromáticos |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/sarten-plato-y-espatula-monocromaticos__BN3D-003033.jpg | https://blacknet3d.com/api/library/download/003033 (login) |
| BN3D-003032 | Skratcher |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/skratcher__BN3D-003032.jpg | https://blacknet3d.com/api/library/download/003032 (login) |
| BN3D-003031 | Espada de espuma para piscina en un solo color |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/espada-de-espuma-para-piscina-en-un-solo-color__BN3D-003031.jpg | https://blacknet3d.com/api/library/download/003031 (login) |
| BN3D-003028 | BAT 2.0 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/bat-2-0__BN3D-003028.jpg | https://blacknet3d.com/api/library/download/003028 (login) |
| BN3D-003027 | Llavero de papelera grande |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-de-papelera-grande__BN3D-003027.jpg | https://blacknet3d.com/api/library/download/003027 (login) |
| BN3D-003025 | Clara la Raídora — Videojuego |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/clara-la-raidora-videojuego__BN3D-003025.jpg | https://blacknet3d.com/api/library/download/003025 (login) |
| BN3D-003024 | Figura Kuru de Rikku |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/figura-kuru-de-rikku__BN3D-003024.jpg | https://blacknet3d.com/api/library/download/003024 (login) |
| BN3D-003020 | Soporte para símbolo de 5 colores con pausa |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/soporte-para-simbolo-de-5-colores-con-pausa__BN3D-003020.jpg | https://blacknet3d.com/api/library/download/003020 (login) |
| BN3D-003018 | Monster Definitiva |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/monster-definitiva__BN3D-003018.jpg | https://blacknet3d.com/api/library/download/003018 (login) |
| BN3D-003017 | Llavero Argentina |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-argentina__BN3D-003017.jpg | https://blacknet3d.com/api/library/download/003017 (login) |
| BN3D-003015 | R3D Brasil |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/r3d-brasil__BN3D-003015.jpg | https://blacknet3d.com/api/library/download/003015 (login) |
| BN3D-003014 | Callejeros |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/callejeros__BN3D-003014.jpg | https://blacknet3d.com/api/library/download/003014 (login) |
| BN3D-003013 | Llavero Alemania |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-alemania__BN3D-003013.jpg | https://blacknet3d.com/api/library/download/003013 (login) |
| BN3D-003012 | Llavero BELGRANO |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-belgrano__BN3D-003012.jpg | https://blacknet3d.com/api/library/download/003012 (login) |
| BN3D-003011 | Llavero BOCA |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-boca__BN3D-003011.jpg | https://blacknet3d.com/api/library/download/003011 (login) |
| BN3D-003010 | Llavero BTS |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-bts__BN3D-003010.jpg | https://blacknet3d.com/api/library/download/003010 (login) |
| BN3D-003009 | Llavero capibara |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-capibara__BN3D-003009.jpg | https://blacknet3d.com/api/library/download/003009 (login) |
| BN3D-003008 | Llavero Cerro Porteño |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-cerro-porteno__BN3D-003008.jpg | https://blacknet3d.com/api/library/download/003008 (login) |
| BN3D-003007 | Llavero CHINA |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-china__BN3D-003007.jpg | https://blacknet3d.com/api/library/download/003007 (login) |
| BN3D-003005 | Llavero de Colombia |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-de-colombia__BN3D-003005.jpg | https://blacknet3d.com/api/library/download/003005 (login) |
| BN3D-003004 | Llavero COLON |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-colon__BN3D-003004.jpg | https://blacknet3d.com/api/library/download/003004 (login) |
| BN3D-003003 | Llavero España |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-espana__BN3D-003003.jpg | https://blacknet3d.com/api/library/download/003003 (login) |
| BN3D-003002 | Llavero Estudiantes |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-estudiantes__BN3D-003002.jpg | https://blacknet3d.com/api/library/download/003002 (login) |
| BN3D-003001 | Llavero Francia |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-francia__BN3D-003001.jpg | https://blacknet3d.com/api/library/download/003001 (login) |
| BN3D-003000 | Llavero HP |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-hp__BN3D-003000.jpg | https://blacknet3d.com/api/library/download/003000 (login) |
| BN3D-002999 | Llavero HP |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-hp__BN3D-002999.jpg | https://blacknet3d.com/api/library/download/002999 (login) |
| BN3D-002998 | Llavero independiente |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-independiente__BN3D-002998.jpg | https://blacknet3d.com/api/library/download/002998 (login) |
| BN3D-002997 | Llavero Italia |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-italia__BN3D-002997.jpg | https://blacknet3d.com/api/library/download/002997 (login) |
| BN3D-002996 | Llavero LOS PIOJOS |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-los-piojos__BN3D-002996.jpg | https://blacknet3d.com/api/library/download/002996 (login) |
| BN3D-002995 | Llavero Messi |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-messi__BN3D-002995.jpg | https://blacknet3d.com/api/library/download/002995 (login) |
| BN3D-002994 | Llavero México |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-mexico__BN3D-002994.jpg | https://blacknet3d.com/api/library/download/002994 (login) |
| BN3D-002992 | R3D — Llavero MK |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/r3d-llavero-mk__BN3D-002992.jpg | https://blacknet3d.com/api/library/download/002992 (login) |
| BN3D-002990 | Llavero NOB |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-nob__BN3D-002990.jpg | https://blacknet3d.com/api/library/download/002990 (login) |
| BN3D-002989 | Llavero OLIMPIA |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-olimpia__BN3D-002989.jpg | https://blacknet3d.com/api/library/download/002989 (login) |
| BN3D-002988 | Llavero Paraguay |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-paraguay__BN3D-002988.jpg | https://blacknet3d.com/api/library/download/002988 (login) |
| BN3D-002987 | Llavero Patrico |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-patrico__BN3D-002987.jpg | https://blacknet3d.com/api/library/download/002987 (login) |
| BN3D-002986 | Llavero Patricio Rey |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-patricio-rey__BN3D-002986.jpg | https://blacknet3d.com/api/library/download/002986 (login) |
| BN3D-002984 | Llavero Portugal |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-portugal__BN3D-002984.jpg | https://blacknet3d.com/api/library/download/002984 (login) |
| BN3D-002983 | Llavero RC |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-rc__BN3D-002983.jpg | https://blacknet3d.com/api/library/download/002983 (login) |
| BN3D-002982 | Llavero RIVER |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-river__BN3D-002982.jpg | https://blacknet3d.com/api/library/download/002982 (login) |
| BN3D-002981 | Llavero San Lorenzo |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-san-lorenzo__BN3D-002981.jpg | https://blacknet3d.com/api/library/download/002981 (login) |
| BN3D-002980 | Llavero SHOOTER |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-shooter__BN3D-002980.jpg | https://blacknet3d.com/api/library/download/002980 (login) |
| BN3D-002975 | Llavero Stranger Things |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-stranger-things__BN3D-002975.jpg | https://blacknet3d.com/api/library/download/002975 (login) |
| BN3D-002974 | Llavero Super Dad Mom |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-super-dad-mom__BN3D-002974.jpg | https://blacknet3d.com/api/library/download/002974 (login) |
| BN3D-002973 | Puente Einstein Rosen |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/puente-einstein-rosen__BN3D-002973.jpg | https://blacknet3d.com/api/library/download/002973 (login) |
| BN3D-002972 | Casco Modern Daredevil |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/casco-modern-daredevil__BN3D-002972.jpg | https://blacknet3d.com/api/library/download/002972 (login) |
| BN3D-002968 | Casco de Green Ranger |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/casco-de-green-ranger__BN3D-002968.jpg | https://blacknet3d.com/api/library/download/002968 (login) |
| BN3D-002967 | Casco Gundam Heavyarms EW |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/casco-gundam-heavyarms-ew__BN3D-002967.jpg | https://blacknet3d.com/api/library/download/002967 (login) |
| BN3D-002966 | Máscara Bullseye |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/mascara-bullseye__BN3D-002966.jpg | https://blacknet3d.com/api/library/download/002966 (login) |
| BN3D-002965 | La Máscara |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/la-mascara__BN3D-002965.jpg | https://blacknet3d.com/api/library/download/002965 (login) |
| BN3D-002961 | Máscara de Mr Yosh |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/mascara-de-mr-yosh__BN3D-002961.jpg | https://blacknet3d.com/api/library/download/002961 (login) |
| BN3D-002960 | John Wick y su pitbull fan art |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/john-wick-y-su-pitbull-fan-art__BN3D-002960.jpg | https://blacknet3d.com/api/library/download/002960 (login) |
| BN3D-002950 | Jack Skellington |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/jack-skellington__BN3D-002950.jpg | https://blacknet3d.com/api/library/download/002950 (login) |
| BN3D-002945 | Zeno |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/zeno__BN3D-002945.jpg | https://blacknet3d.com/api/library/download/002945 (login) |
| BN3D-002936 | Tooned F150 Toonitruck |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/tooned-f150-toonitruck__BN3D-002936.jpg | https://blacknet3d.com/api/library/download/002936 (login) |
| BN3D-002921 | Piemon Clown King — 15 cm |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/piemon-clown-king-15-cm__BN3D-002921.jpg | https://blacknet3d.com/api/library/download/002921 (login) |
| BN3D-002919 | Mano Brown – O Brabo das Ruas |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mano-brown-o-brabo-das-ruas__BN3D-002919.jpg | https://blacknet3d.com/api/library/download/002919 (login) |
| BN3D-002918 | ET Maromba |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/et-maromba__BN3D-002918.jpg | https://blacknet3d.com/api/library/download/002918 (login) |
| BN3D-002917 | Motoqueiro Fantasma |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/motoqueiro-fantasma__BN3D-002917.jpg | https://blacknet3d.com/api/library/download/002917 (login) |
| BN3D-002914 | Chapulin Colorado figura multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/chapulin-colorado-figura-multipartes__BN3D-002914.jpg | https://blacknet3d.com/api/library/download/002914 (login) |
| BN3D-002908 | Snoopy |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/snoopy__BN3D-002908.jpg | https://blacknet3d.com/api/library/download/002908 (login) |
| BN3D-002905 | Pong Arcade Juego de salón Marco para fotos kit sin soportes, sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/pong-arcade-juego-de-salon-marco-para-fotos-kit-sin-soportes-sin-ams__BN3D-002905.jpg | https://blacknet3d.com/api/library/download/002905 (login) |
| BN3D-002903 | Frogger Marco de imagen tipo arcade Kit Sin soportes, sin AMS, sin pegamento | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/frogger-marco-de-imagen-tipo-arcade-kit-sin-soportes-sin-ams-sin-pegamento__BN3D-002903.jpg | https://blacknet3d.com/api/library/download/002903 (login) |
| BN3D-002902 | Marco para cuadro de juego arcade de Tetris, kit sin soportes, sin AMS, sin pegamento | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/marco-para-cuadro-de-juego-arcade-de-tetris-kit-sin-soportes-sin-ams-sin-pegamento__BN3D-002902.jpg | https://blacknet3d.com/api/library/download/002902 (login) |
| BN3D-002901 | Marco de fotos arcade de Pac-Man, kit sin soportes, sin AMS, sin pegamento | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/marco-de-fotos-arcade-de-pac-man-kit-sin-soportes-sin-ams-sin-pegamento__BN3D-002901.jpg | https://blacknet3d.com/api/library/download/002901 (login) |
| BN3D-002892 | Bingo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bingo__BN3D-002892.jpg | https://blacknet3d.com/api/library/download/002892 (login) |
| BN3D-002890 | Kit chaveiro The Devil Prada |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/kit-chaveiro-the-devil-prada__BN3D-002890.jpg | https://blacknet3d.com/api/library/download/002890 (login) |
| BN3D-002889 | Plug-n-Play, Multi-Pack |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/plug-n-play-multi-pack__BN3D-002889.jpg | https://blacknet3d.com/api/library/download/002889 (login) |
| BN3D-002883 | Delta Force Garras de Vishdel 骇爪维什戴尔第2版 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/delta-force-garras-de-vishdel-2__BN3D-002883.jpg | https://blacknet3d.com/api/library/download/002883 (login) |
| BN3D-002882 | Mai Xiaowen, Hacker Claws de Delta Force |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mai-xiaowen-hacker-claws-de-delta-force__BN3D-002882.jpg | https://blacknet3d.com/api/library/download/002882 (login) |
| BN3D-002881 | Operación Delta: Sin nombre, versión 3 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/operacion-delta-sin-nombre-version-3__BN3D-002881.jpg | https://blacknet3d.com/api/library/download/002881 (login) |
| BN3D-002880 | Rei Saber (Versión en piezas separadas) |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/rei-saber-version-en-piezas-separadas__BN3D-002880.jpg | https://blacknet3d.com/api/library/download/002880 (login) |
| BN3D-002879 | Veyron de la Operación Delta sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/veyron-de-la-operacion-delta-sin-ams__BN3D-002879.jpg | https://blacknet3d.com/api/library/download/002879 (login) |
| BN3D-002877 | Doutor Abelha Haji da Ação Delta |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/doutor-abelha-haji-da-acao-delta__BN3D-002877.jpg | https://blacknet3d.com/api/library/download/002877 (login) |
| BN3D-002876 | Operación Delta Ururu |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/operacion-delta-ururu__BN3D-002876.jpg | https://blacknet3d.com/api/library/download/002876 (login) |
| BN3D-002875 | Saïd Coruja-rasteira da Operação Delta |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/said-coruja-rasteira-da-operacao-delta__BN3D-002875.jpg | https://blacknet3d.com/api/library/download/002875 (login) |
| BN3D-002874 | Borboleta de Operación Delta |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/borboleta-de-operacion-delta__BN3D-002874.jpg | https://blacknet3d.com/api/library/download/002874 (login) |
| BN3D-002873 | Operación Delta 乌小蛋 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/operacion-delta__BN3D-002873.jpg | https://blacknet3d.com/api/library/download/002873 (login) |
| BN3D-002872 | Lobo rojo Rosa de oro |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lobo-rojo-rosa-de-oro__BN3D-002872.jpg | https://blacknet3d.com/api/library/download/002872 (login) |
| BN3D-002871 | World of Warcraft Q版索尔 cuarta versión |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/world-of-warcraft-q-cuarta-version__BN3D-002871.jpg | https://blacknet3d.com/api/library/download/002871 (login) |
| BN3D-002870 | Ayanami Rei en piezas con ojos 1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/ayanami-rei-en-piezas-con-ojos-1__BN3D-002870.jpg | https://blacknet3d.com/api/library/download/002870 (login) |
| BN3D-002869 | Mujer de hielo desmontada |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mujer-de-hielo-desmontada__BN3D-002869.jpg | https://blacknet3d.com/api/library/download/002869 (login) |
| BN3D-002868 | Mizuno Ami desmontable 16 cm |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mizuno-ami-desmontable-16-cm__BN3D-002868.jpg | https://blacknet3d.com/api/library/download/002868 (login) |
| BN3D-002867 | Asuka, piezas separadas, 13.5 cm |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/asuka-piezas-separadas-13-5-cm__BN3D-002867.jpg | https://blacknet3d.com/api/library/download/002867 (login) |
| BN3D-002866 | Sailor Moon desmontable 18 cm |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/sailor-moon-desmontable-18-cm__BN3D-002866.jpg | https://blacknet3d.com/api/library/download/002866 (login) |
| BN3D-002865 | Raiden |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/raiden__BN3D-002865.jpg | https://blacknet3d.com/api/library/download/002865 (login) |
| BN3D-002860 | Crânio Pain |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cranio-pain__BN3D-002860.jpg | https://blacknet3d.com/api/library/download/002860 (login) |
| BN3D-002853 | Hellboy fan art multiparts No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/hellboy-fan-art-multiparts-no-ams__BN3D-002853.jpg | https://blacknet3d.com/api/library/download/002853 (login) |
| BN3D-002848 | Connect4 Vortext completo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/connect4-vortext-completo__BN3D-002848.jpg | https://blacknet3d.com/api/library/download/002848 (login) |
| BN3D-002846 | Cohete giratorio (A1 Mini) |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cohete-giratorio-a1-mini__BN3D-002846.jpg | https://blacknet3d.com/api/library/download/002846 (login) |
| BN3D-002845 | TAZ rock |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/taz-rock__BN3D-002845.jpg | https://blacknet3d.com/api/library/download/002845 (login) |
| BN3D-002837 | Mori Sorter – Juguete de aprendizaje inspirado en Montessori |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mori-sorter-juguete-de-aprendizaje-inspirado-en-montessori__BN3D-002837.jpg | https://blacknet3d.com/api/library/download/002837 (login) |
| BN3D-002835 | Serie Goofy – Alien ojos móviles sin AMS de Toy Story | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/serie-goofy-alien-ojos-moviles-sin-ams-de-toy-story__BN3D-002835.jpg | https://blacknet3d.com/api/library/download/002835 (login) |
| BN3D-002829 | Fidget de hélice triple de paso imposible |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/fidget-de-helice-triple-de-paso-imposible__BN3D-002829.jpg | https://blacknet3d.com/api/library/download/002829 (login) |
| BN3D-002828 | Macetero con patas |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/macetero-con-patas__BN3D-002828.jpg | https://blacknet3d.com/api/library/download/002828 (login) |
| BN3D-002826 | Compañero Ganso para Monitor |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/companero-ganso-para-monitor__BN3D-002826.jpg | https://blacknet3d.com/api/library/download/002826 (login) |
| BN3D-002825 | Soporte para control de Blastoise |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-control-de-blastoise__BN3D-002825.jpg | https://blacknet3d.com/api/library/download/002825 (login) |
| BN3D-002823 | Alien Knittedg 100 Escala |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/alien-knittedg-100-escala__BN3D-002823.jpg | https://blacknet3d.com/api/library/download/002823 (login) |
| BN3D-002821 | Soporte para control de God of War |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-control-de-god-of-war__BN3D-002821.jpg | https://blacknet3d.com/api/library/download/002821 (login) |
| BN3D-002819 | Woody Peaky |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/woody-peaky__BN3D-002819.jpg | https://blacknet3d.com/api/library/download/002819 (login) |
| BN3D-002816 | Figuras Kpop Demon Hunter Rumi con atuendo clásico |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/figuras-kpop-demon-hunter-rumi-con-atuendo-clasico__BN3D-002816.jpg | https://blacknet3d.com/api/library/download/002816 (login) |
| BN3D-002815 | Figurines Neko — Kpop Demon Hunters — Mira |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/figurines-neko-kpop-demon-hunters-mira__BN3D-002815.jpg | https://blacknet3d.com/api/library/download/002815 (login) |
| BN3D-002814 | K-POP Demon Hunters Zoey |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/k-pop-demon-hunters-zoey__BN3D-002814.jpg | https://blacknet3d.com/api/library/download/002814 (login) |
| BN3D-002808 | Juego de construcción de cargadora compacta |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juego-de-construccion-de-cargadora-compacta__BN3D-002808.jpg | https://blacknet3d.com/api/library/download/002808 (login) |
| BN3D-002805 | Fidget giratorio Storm Trooper |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/fidget-giratorio-storm-trooper__BN3D-002805.jpg | https://blacknet3d.com/api/library/download/002805 (login) |
| BN3D-002804 | Fidget de giro de casco mandaloriano |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/fidget-de-giro-de-casco-mandaloriano__BN3D-002804.jpg | https://blacknet3d.com/api/library/download/002804 (login) |
| BN3D-002803 | Cierre central para "La última bolsa de café" |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cierre-central-para-la-ultima-bolsa-de-cafe__BN3D-002803.jpg | https://blacknet3d.com/api/library/download/002803 (login) |
| BN3D-002802 | Pinza de café rediseñada |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pinza-de-cafe-redisenada__BN3D-002802.jpg | https://blacknet3d.com/api/library/download/002802 (login) |
| BN3D-002801 | Clip de café mini rediseñado |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/clip-de-cafe-mini-redisenado__BN3D-002801.jpg | https://blacknet3d.com/api/library/download/002801 (login) |
| BN3D-002800 | Bote de basura para portavasos |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bote-de-basura-para-portavasos__BN3D-002800.jpg | https://blacknet3d.com/api/library/download/002800 (login) |
| BN3D-002799 | Dispensador de chicles para portavasos |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/dispensador-de-chicles-para-portavasos__BN3D-002799.jpg | https://blacknet3d.com/api/library/download/002799 (login) |
| BN3D-002798 | Bote de basura para portavasos |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bote-de-basura-para-portavasos__BN3D-002798.jpg | https://blacknet3d.com/api/library/download/002798 (login) |
| BN3D-002794 | Lámpara retro con estructura de cesta para Strala y E27 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-retro-con-estructura-de-cesta-para-strala-y-e27__BN3D-002794.jpg | https://blacknet3d.com/api/library/download/002794 (login) |
| BN3D-002793 | Réplica del escaneo 3D de la estatua de David de Miguel Ángel |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/replica-del-escaneo-3d-de-la-estatua-de-david-de-miguel-angel__BN3D-002793.jpg | https://blacknet3d.com/api/library/download/002793 (login) |
| BN3D-002789 | Rodamientos de bolas (608, 6000, 6001, 6002) Impresión en el sitio |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/rodamientos-de-bolas-608-6000-6001-6002-impresion-en-el-sitio__BN3D-002789.jpg | https://blacknet3d.com/api/library/download/002789 (login) |
| BN3D-002788 | Soporte para control Hornet de Hollow Knight |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-control-hornet-de-hollow-knight__BN3D-002788.jpg | https://blacknet3d.com/api/library/download/002788 (login) |
| BN3D-002787 | Soporte universal para mando inspirado en Lobezno |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-universal-para-mando-inspirado-en-lobezno__BN3D-002787.jpg | https://blacknet3d.com/api/library/download/002787 (login) |
| BN3D-002784 | Rodillo masajeador de pies de reflexología |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/rodillo-masajeador-de-pies-de-reflexologia__BN3D-002784.jpg | https://blacknet3d.com/api/library/download/002784 (login) |
| BN3D-002781 | Limau Link – Juguete antiestrés de cítricos encadenados, probado contra caídas |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/limau-link-juguete-antiestres-de-citricos-encadenados-probado-contra-caidas__BN3D-002781.jpg | https://blacknet3d.com/api/library/download/002781 (login) |
| BN3D-002779 | Kit de pesca — Tarjeta de cumpleaños completa |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/kit-de-pesca-tarjeta-de-cumpleanos-completa__BN3D-002779.jpg | https://blacknet3d.com/api/library/download/002779 (login) |
| BN3D-002777 | Mini Ruleta |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mini-ruleta__BN3D-002777.jpg | https://blacknet3d.com/api/library/download/002777 (login) |
| BN3D-002776 | Pelota de tenis sin aire 2.0 Pickleball Wiffle |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pelota-de-tenis-sin-aire-2-0-pickleball-wiffle__BN3D-002776.jpg | https://blacknet3d.com/api/library/download/002776 (login) |
| BN3D-002775 | Fidget clicker de mantequilla derretida y normal (2 tamaños) |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/fidget-clicker-de-mantequilla-derretida-y-normal-2-tamanos__BN3D-002775.jpg | https://blacknet3d.com/api/library/download/002775 (login) |
| BN3D-002774 | Cristiano Ronaldo CR7 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cristiano-ronaldo-cr7__BN3D-002774.jpg | https://blacknet3d.com/api/library/download/002774 (login) |
| BN3D-002771 | Navaja multiusos plegable con botón de bloqueo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/navaja-multiusos-plegable-con-boton-de-bloqueo__BN3D-002771.jpg | https://blacknet3d.com/api/library/download/002771 (login) |
| BN3D-002769 | Juego de ajedrez minimalista plegable y portátil |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juego-de-ajedrez-minimalista-plegable-y-portatil__BN3D-002769.jpg | https://blacknet3d.com/api/library/download/002769 (login) |
| BN3D-002768 | Jardín de juguetes de maíz fidget |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/jardin-de-juguetes-de-maiz-fidget__BN3D-002768.jpg | https://blacknet3d.com/api/library/download/002768 (login) |
| BN3D-002766 | Reliquia del Lado Oscuro |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/reliquia-del-lado-oscuro__BN3D-002766.jpg | https://blacknet3d.com/api/library/download/002766 (login) |
| BN3D-002765 | Soporte de hombro para taladro |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-de-hombro-para-taladro__BN3D-002765.jpg | https://blacknet3d.com/api/library/download/002765 (login) |
| BN3D-002761 | Freezer Negro |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/freezer-negro__BN3D-002761.jpg | https://blacknet3d.com/api/library/download/002761 (login) |
| BN3D-002760 | Cooler Forma Final |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cooler-forma-final__BN3D-002760.jpg | https://blacknet3d.com/api/library/download/002760 (login) |
| BN3D-002759 | Cooler Dorado |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cooler-dorado__BN3D-002759.jpg | https://blacknet3d.com/api/library/download/002759 (login) |
| BN3D-002754 | Androide 16 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/androide-16__BN3D-002754.jpg | https://blacknet3d.com/api/library/download/002754 (login) |
| BN3D-002751 | Juego de pasta: caja de pasta, fideos, tazón y tenedor divertido |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juego-de-pasta-caja-de-pasta-fideos-tazon-y-tenedor-divertido__BN3D-002751.jpg | https://blacknet3d.com/api/library/download/002751 (login) |
| BN3D-002750 | Juego de pasta: Tarro de salsa de tomate |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juego-de-pasta-tarro-de-salsa-de-tomate__BN3D-002750.jpg | https://blacknet3d.com/api/library/download/002750 (login) |
| BN3D-002748 | Juego de Pasta: Juguete Tomate Giratorio |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juego-de-pasta-juguete-tomate-giratorio__BN3D-002748.jpg | https://blacknet3d.com/api/library/download/002748 (login) |
| BN3D-002747 | Fidget de paso de Manzana Acaramelada |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/fidget-de-paso-de-manzana-acaramelada__BN3D-002747.jpg | https://blacknet3d.com/api/library/download/002747 (login) |
| BN3D-002746 | Rebanada de pizza mini pixel (2 estilos) |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/rebanada-de-pizza-mini-pixel-2-estilos__BN3D-002746.jpg | https://blacknet3d.com/api/library/download/002746 (login) |
| BN3D-002745 | Cajas de Pizza para Fidgets de Mini Pizza Pixel |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cajas-de-pizza-para-fidgets-de-mini-pizza-pixel__BN3D-002745.jpg | https://blacknet3d.com/api/library/download/002745 (login) |
| BN3D-002743 | Juguete antiestrés de muslo de pavo mini píxel |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juguete-antiestres-de-muslo-de-pavo-mini-pixel__BN3D-002743.jpg | https://blacknet3d.com/api/library/download/002743 (login) |
| BN3D-002741 | Huevo resbaladizo anti-estrés |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/huevo-resbaladizo-anti-estres__BN3D-002741.jpg | https://blacknet3d.com/api/library/download/002741 (login) |
| BN3D-002740 | Fidget de taza de café que se derrama y rellena |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/fidget-de-taza-de-cafe-que-se-derrama-y-rellena__BN3D-002740.jpg | https://blacknet3d.com/api/library/download/002740 (login) |
| BN3D-002739 | Juego de tarta de cumpleaños con velas LED y cerillas |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juego-de-tarta-de-cumpleanos-con-velas-led-y-cerillas__BN3D-002739.jpg | https://blacknet3d.com/api/library/download/002739 (login) |
| BN3D-002738 | Fidget de bate y pelota con pasador (2 tamaños) |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/fidget-de-bate-y-pelota-con-pasador-2-tamanos__BN3D-002738.jpg | https://blacknet3d.com/api/library/download/002738 (login) |
| BN3D-002725 | Tarjeta de kit de Elekid |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/tarjeta-de-kit-de-elekid__BN3D-002725.jpg | https://blacknet3d.com/api/library/download/002725 (login) |
| BN3D-002719 | Tarjeta kit de Mewtwo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/tarjeta-kit-de-mewtwo__BN3D-002719.jpg | https://blacknet3d.com/api/library/download/002719 (login) |
| BN3D-002705 | Tarjeta de kit de Pokémon #026 — Raichu |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/tarjeta-de-kit-de-pokemon-026-raichu__BN3D-002705.jpg | https://blacknet3d.com/api/library/download/002705 (login) |
| BN3D-002682 | Inodoro Lite |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/inodoro-lite__BN3D-002682.jpg | https://blacknet3d.com/api/library/download/002682 (login) |
| BN3D-002679 | Juguete articulado Cebra |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juguete-articulado-cebra__BN3D-002679.jpg | https://blacknet3d.com/api/library/download/002679 (login) |
| BN3D-002678 | Juguete articulado Tob Tobi Tob Tobi Tob |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juguete-articulado-tob-tobi-tob-tobi-tob__BN3D-002678.jpg | https://blacknet3d.com/api/library/download/002678 (login) |
| BN3D-002677 | Juguete articulado espaguetis toilette |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juguete-articulado-espaguetis-toilette__BN3D-002677.jpg | https://blacknet3d.com/api/library/download/002677 (login) |
| BN3D-002676 | Ballerino lololo — Juguete articulado |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/ballerino-lololo-juguete-articulado__BN3D-002676.jpg | https://blacknet3d.com/api/library/download/002676 (login) |
| BN3D-002675 | Roger el alienígena de American Dad |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/roger-el-alienigena-de-american-dad__BN3D-002675.jpg | https://blacknet3d.com/api/library/download/002675 (login) |
| BN3D-002674 | Mordicchio de Futurama |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mordicchio-de-futurama__BN3D-002674.jpg | https://blacknet3d.com/api/library/download/002674 (login) |
| BN3D-002673 | Karkerkar kurkur |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/karkerkar-kurkur__BN3D-002673.jpg | https://blacknet3d.com/api/library/download/002673 (login) |
| BN3D-002672 | Juguete Baby Karkerkar Kurkur |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juguete-baby-karkerkar-kurkur__BN3D-002672.jpg | https://blacknet3d.com/api/library/download/002672 (login) |
| BN3D-002671 | Pot-Hotspot — juguete — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/pot-hotspot-juguete-sin-ams__BN3D-002671.jpg | https://blacknet3d.com/api/library/download/002671 (login) |
| BN3D-002670 | Chiclera bicicletera — Juguete articulado — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/chiclera-bicicletera-juguete-articulado-sin-ams__BN3D-002670.jpg | https://blacknet3d.com/api/library/download/002670 (login) |
| BN3D-002669 | Bender edición urbana — Juguete de Futurama |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bender-edicion-urbana-juguete-de-futurama__BN3D-002669.jpg | https://blacknet3d.com/api/library/download/002669 (login) |
| BN3D-002668 | Mordicchio urban — juguete de Futurama |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mordicchio-urban-juguete-de-futurama__BN3D-002668.jpg | https://blacknet3d.com/api/library/download/002668 (login) |
| BN3D-002667 | Bombardino cocodrilo — juguete articulado — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/bombardino-cocodrilo-juguete-articulado-sin-ams__BN3D-002667.jpg | https://blacknet3d.com/api/library/download/002667 (login) |
| BN3D-002666 | Ganganzelli trulala — Juguete articulado — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/ganganzelli-trulala-juguete-articulado-sin-ams__BN3D-002666.jpg | https://blacknet3d.com/api/library/download/002666 (login) |
| BN3D-002664 | Chihuahuini tacossini — Juguete articulado — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/chihuahuini-tacossini-juguete-articulado-sin-ams__BN3D-002664.jpg | https://blacknet3d.com/api/library/download/002664 (login) |
| BN3D-002661 | Chachechichachachachi — No AMS — Juguete | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/chachechichachachachi-no-ams-juguete__BN3D-002661.jpg | https://blacknet3d.com/api/library/download/002661 (login) |
| BN3D-002659 | Hannibal Lecter — Figura de acción — juguete |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/hannibal-lecter-figura-de-accion-juguete__BN3D-002659.jpg | https://blacknet3d.com/api/library/download/002659 (login) |
| BN3D-002658 | Miércoles Addams edición kawaii |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/miercoles-addams-edicion-kawaii__BN3D-002658.jpg | https://blacknet3d.com/api/library/download/002658 (login) |
| BN3D-002656 | Annabelle — Sin AMS — múltiples partes — Personajes de películas | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/annabelle-sin-ams-multiples-partes-personajes-de-peliculas__BN3D-002656.jpg | https://blacknet3d.com/api/library/download/002656 (login) |
| BN3D-002655 | Sr. Patata — Sin AMS — Juguete articulado | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/sr-patata-sin-ams-juguete-articulado__BN3D-002655.jpg | https://blacknet3d.com/api/library/download/002655 (login) |
| BN3D-002654 | Perry el ornitorrinco — Sin AMS — Multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/perry-el-ornitorrinco-sin-ams-multipartes__BN3D-002654.jpg | https://blacknet3d.com/api/library/download/002654 (login) |
| BN3D-002653 | Hamm — Toy Story — Sin AMS — Hucha | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/hamm-toy-story-sin-ams-hucha__BN3D-002653.jpg | https://blacknet3d.com/api/library/download/002653 (login) |
| BN3D-002652 | Dexter — Sin AMS — Multipartes — Laboratorio de Dexter | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/dexter-sin-ams-multipartes-laboratorio-de-dexter__BN3D-002652.jpg | https://blacknet3d.com/api/library/download/002652 (login) |
| BN3D-002651 | Señora Potato sin AMS multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/senora-potato-sin-ams-multipartes__BN3D-002651.jpg | https://blacknet3d.com/api/library/download/002651 (login) |
| BN3D-002650 | Rex — Sin AMS — Juguete articulado | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/rex-sin-ams-juguete-articulado__BN3D-002650.jpg | https://blacknet3d.com/api/library/download/002650 (login) |
| BN3D-002649 | BMO multi-pieza sin AMS de Hora de aventuras | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/bmo-multi-pieza-sin-ams-de-hora-de-aventuras__BN3D-002649.jpg | https://blacknet3d.com/api/library/download/002649 (login) |
| BN3D-002648 | Lumière (La Bella y la Bestia) — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/lumiere-la-bella-y-la-bestia-sin-ams__BN3D-002648.jpg | https://blacknet3d.com/api/library/download/002648 (login) |
| BN3D-002647 | Mr. Bean |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mr-bean__BN3D-002647.jpg | https://blacknet3d.com/api/library/download/002647 (login) |
| BN3D-002646 | Tony Montana — No AMS (Scarface) | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/tony-montana-no-ams-scarface__BN3D-002646.jpg | https://blacknet3d.com/api/library/download/002646 (login) |
| BN3D-002645 | Saul Goodman |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/saul-goodman__BN3D-002645.jpg | https://blacknet3d.com/api/library/download/002645 (login) |
| BN3D-002644 | Dexter Morgan — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/dexter-morgan-sin-ams__BN3D-002644.jpg | https://blacknet3d.com/api/library/download/002644 (login) |
| BN3D-002643 | Samara — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/samara-sin-ams__BN3D-002643.jpg | https://blacknet3d.com/api/library/download/002643 (login) |
| BN3D-002639 | E. T. — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/e-t-sin-ams__BN3D-002639.jpg | https://blacknet3d.com/api/library/download/002639 (login) |
| BN3D-002638 | Al Capone |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/al-capone__BN3D-002638.jpg | https://blacknet3d.com/api/library/download/002638 (login) |
| BN3D-002637 | Michael Jackson sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/michael-jackson-sin-ams__BN3D-002637.jpg | https://blacknet3d.com/api/library/download/002637 (login) |
| BN3D-002636 | Mike Ehrmantraut — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/mike-ehrmantraut-sin-ams__BN3D-002636.jpg | https://blacknet3d.com/api/library/download/002636 (login) |
| BN3D-002635 | Billie Eilish |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/billie-eilish__BN3D-002635.jpg | https://blacknet3d.com/api/library/download/002635 (login) |
| BN3D-002634 | Bruce Lee sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/bruce-lee-sin-ams__BN3D-002634.jpg | https://blacknet3d.com/api/library/download/002634 (login) |
| BN3D-002633 | Ronny Mc wise — combinación |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/ronny-mc-wise-combinacion__BN3D-002633.jpg | https://blacknet3d.com/api/library/download/002633 (login) |
| BN3D-002631 | Jonny Bravo sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/jonny-bravo-sin-ams__BN3D-002631.jpg | https://blacknet3d.com/api/library/download/002631 (login) |
| BN3D-002630 | Mini Giulio Cesare — Sin AMS — El juguete de Dano | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/mini-giulio-cesare-sin-ams-el-juguete-de-dano__BN3D-002630.jpg | https://blacknet3d.com/api/library/download/002630 (login) |
| BN3D-002629 | Mini guerrero chino — Sin AMS — Juguete de Dano | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/mini-guerrero-chino-sin-ams-juguete-de-dano__BN3D-002629.jpg | https://blacknet3d.com/api/library/download/002629 (login) |
| BN3D-002628 | Baracus (El Equipo A) sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/baracus-el-equipo-a-sin-ams__BN3D-002628.jpg | https://blacknet3d.com/api/library/download/002628 (login) |
| BN3D-002627 | Bloques de construcción creativos — Sin AMS — El juguete de Dano | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/bloques-de-construccion-creativos-sin-ams-el-juguete-de-dano__BN3D-002627.jpg | https://blacknet3d.com/api/library/download/002627 (login) |
| BN3D-002626 | Pez cúbico (Narval) — Sin AMS — Juguete de Dano | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/pez-cubico-narval-sin-ams-juguete-de-dano__BN3D-002626.jpg | https://blacknet3d.com/api/library/download/002626 (login) |
| BN3D-002625 | Marilyn Monroe |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/marilyn-monroe__BN3D-002625.jpg | https://blacknet3d.com/api/library/download/002625 (login) |
| BN3D-002624 | Marty McFly sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/marty-mcfly-sin-ams__BN3D-002624.jpg | https://blacknet3d.com/api/library/download/002624 (login) |
| BN3D-002623 | The Rock — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/the-rock-sin-ams__BN3D-002623.jpg | https://blacknet3d.com/api/library/download/002623 (login) |
| BN3D-002622 | Bob Marley |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bob-marley__BN3D-002622.jpg | https://blacknet3d.com/api/library/download/002622 (login) |
| BN3D-002621 | Pollito lindo minimalista — Sin AMS — Juguete de Dano | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/pollito-lindo-minimalista-sin-ams-juguete-de-dano__BN3D-002621.jpg | https://blacknet3d.com/api/library/download/002621 (login) |
| BN3D-002620 | John Rambo — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/john-rambo-sin-ams__BN3D-002620.jpg | https://blacknet3d.com/api/library/download/002620 (login) |
| BN3D-002619 | Mini chibi Heisenberg — AMS un solo color |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mini-chibi-heisenberg-ams-un-solo-color__BN3D-002619.jpg | https://blacknet3d.com/api/library/download/002619 (login) |
| BN3D-002618 | Albert Einstein |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/albert-einstein__BN3D-002618.jpg | https://blacknet3d.com/api/library/download/002618 (login) |
| BN3D-002617 | Snoop Dogg |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/snoop-dogg__BN3D-002617.jpg | https://blacknet3d.com/api/library/download/002617 (login) |
| BN3D-002616 | Gremlins sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/gremlins-sin-ams__BN3D-002616.jpg | https://blacknet3d.com/api/library/download/002616 (login) |
| BN3D-002615 | RoboCop |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/robocop__BN3D-002615.jpg | https://blacknet3d.com/api/library/download/002615 (login) |
| BN3D-002614 | Freddie Mercury |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/freddie-mercury__BN3D-002614.jpg | https://blacknet3d.com/api/library/download/002614 (login) |
| BN3D-002613 | Bud Spencer — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/bud-spencer-sin-ams__BN3D-002613.jpg | https://blacknet3d.com/api/library/download/002613 (login) |
| BN3D-002612 | Chuck Norris — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/chuck-norris-sin-ams__BN3D-002612.jpg | https://blacknet3d.com/api/library/download/002612 (login) |
| BN3D-002611 | Ciuchino — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/ciuchino-sin-ams__BN3D-002611.jpg | https://blacknet3d.com/api/library/download/002611 (login) |
| BN3D-002610 | Mini Pennywise — Sin AMS — Juguete Llavero | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/mini-pennywise-sin-ams-juguete-llavero__BN3D-002610.jpg | https://blacknet3d.com/api/library/download/002610 (login) |
| BN3D-002609 | Jessie — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/jessie-sin-ams__BN3D-002609.jpg | https://blacknet3d.com/api/library/download/002609 (login) |
| BN3D-002604 | Fiona — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/fiona-sin-ams__BN3D-002604.jpg | https://blacknet3d.com/api/library/download/002604 (login) |
| BN3D-002603 | Cubo de Rubik de 20 cm con 4 cajones ocultos |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cubo-de-rubik-de-20-cm-con-4-cajones-ocultos__BN3D-002603.jpg | https://blacknet3d.com/api/library/download/002603 (login) |
| BN3D-002602 | Mini Brian Griffin — Sin AMS — Juguete Llavero | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/mini-brian-griffin-sin-ams-juguete-llavero__BN3D-002602.jpg | https://blacknet3d.com/api/library/download/002602 (login) |
| BN3D-002601 | Pequeña Flor — Sin AMS — Juguete Llavero | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/pequena-flor-sin-ams-juguete-llavero__BN3D-002601.jpg | https://blacknet3d.com/api/library/download/002601 (login) |
| BN3D-002600 | Pelota blanda para girar al presionar |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pelota-blanda-para-girar-al-presionar__BN3D-002600.jpg | https://blacknet3d.com/api/library/download/002600 (login) |
| BN3D-002598 | Toothless Pika No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/toothless-pika-no-ams__BN3D-002598.jpg | https://blacknet3d.com/api/library/download/002598 (login) |
| BN3D-002592 | Caveman |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/caveman__BN3D-002592.jpg | https://blacknet3d.com/api/library/download/002592 (login) |
| BN3D-002591 | Pluto Kawaii |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pluto-kawaii__BN3D-002591.jpg | https://blacknet3d.com/api/library/download/002591 (login) |
| BN3D-002590 | Pluto Chibi Zombie |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pluto-chibi-zombie__BN3D-002590.jpg | https://blacknet3d.com/api/library/download/002590 (login) |
| BN3D-002589 | Minnie Mouse |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/minnie-mouse__BN3D-002589.jpg | https://blacknet3d.com/api/library/download/002589 (login) |
| BN3D-002586 | Goofy kawaii |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/goofy-kawaii__BN3D-002586.jpg | https://blacknet3d.com/api/library/download/002586 (login) |
| BN3D-002585 | Goofy Zombie |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/goofy-zombie__BN3D-002585.jpg | https://blacknet3d.com/api/library/download/002585 (login) |
| BN3D-002584 | La Hormiga Atómica |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/la-hormiga-atomica__BN3D-002584.jpg | https://blacknet3d.com/api/library/download/002584 (login) |
| BN3D-002583 | Peggy |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/peggy__BN3D-002583.jpg | https://blacknet3d.com/api/library/download/002583 (login) |
| BN3D-002582 | Charlie y Peggy |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/charlie-y-peggy__BN3D-002582.jpg | https://blacknet3d.com/api/library/download/002582 (login) |
| BN3D-002578 | Timon y Pumba |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/timon-y-pumba__BN3D-002578.jpg | https://blacknet3d.com/api/library/download/002578 (login) |
| BN3D-002576 | Bartman |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bartman__BN3D-002576.jpg | https://blacknet3d.com/api/library/download/002576 (login) |
| BN3D-002575 | Marvin el Marciano |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/marvin-el-marciano__BN3D-002575.jpg | https://blacknet3d.com/api/library/download/002575 (login) |
| BN3D-002573 | Astro — The Jetson |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/astro-the-jetson__BN3D-002573.jpg | https://blacknet3d.com/api/library/download/002573 (login) |
| BN3D-002571 | Conejo blanco de Alicia en el país de las maravillas |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/conejo-blanco-de-alicia-en-el-pais-de-las-maravillas__BN3D-002571.jpg | https://blacknet3d.com/api/library/download/002571 (login) |
| BN3D-002570 | Jessica y Rogger Rabbit |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/jessica-y-rogger-rabbit__BN3D-002570.jpg | https://blacknet3d.com/api/library/download/002570 (login) |
| BN3D-002569 | Los Imposibles |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/los-imposibles__BN3D-002569.jpg | https://blacknet3d.com/api/library/download/002569 (login) |
| BN3D-002568 | Lagarto Juancho |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lagarto-juancho__BN3D-002568.jpg | https://blacknet3d.com/api/library/download/002568 (login) |
| BN3D-002567 | Picaporte |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/picaporte__BN3D-002567.jpg | https://blacknet3d.com/api/library/download/002567 (login) |
| BN3D-002565 | Rey Leonidas |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/rey-leonidas__BN3D-002565.jpg | https://blacknet3d.com/api/library/download/002565 (login) |
| BN3D-002564 | Pierre Nodoyuna y Patán diorama |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pierre-nodoyuna-y-patan-diorama__BN3D-002564.jpg | https://blacknet3d.com/api/library/download/002564 (login) |
| BN3D-002563 | El Pájaro Loco |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/el-pajaro-loco__BN3D-002563.jpg | https://blacknet3d.com/api/library/download/002563 (login) |
| BN3D-002562 | Pierre Nodoyuna de pie 20 cm |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pierre-nodoyuna-de-pie-20-cm__BN3D-002562.jpg | https://blacknet3d.com/api/library/download/002562 (login) |
| BN3D-002561 | Gambit a tamaño completo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/gambit-a-tamano-completo__BN3D-002561.jpg | https://blacknet3d.com/api/library/download/002561 (login) |
| BN3D-002560 | Samiho Pain |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/samiho-pain__BN3D-002560.jpg | https://blacknet3d.com/api/library/download/002560 (login) |
| BN3D-002557 | Supergirl |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/supergirl__BN3D-002557.jpg | https://blacknet3d.com/api/library/download/002557 (login) |
| BN3D-002553 | Baron Zemo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/baron-zemo__BN3D-002553.jpg | https://blacknet3d.com/api/library/download/002553 (login) |
| BN3D-002552 | Arthas Paladín |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/arthas-paladin__BN3D-002552.jpg | https://blacknet3d.com/api/library/download/002552 (login) |
| BN3D-002551 | Truco o trato — Día de Acción de Gracias — Pin Up |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/truco-o-trato-dia-de-accion-de-gracias-pin-up__BN3D-002551.jpg | https://blacknet3d.com/api/library/download/002551 (login) |
| BN3D-002545 | Urban HeMan |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/urban-heman__BN3D-002545.jpg | https://blacknet3d.com/api/library/download/002545 (login) |
| BN3D-002540 | Shadow Venom Fan Art No AMS Multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/shadow-venom-fan-art-no-ams-multiparts__BN3D-002540.jpg | https://blacknet3d.com/api/library/download/002540 (login) |
| BN3D-002539 | Super Knuckles fan art sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/super-knuckles-fan-art-sin-ams__BN3D-002539.jpg | https://blacknet3d.com/api/library/download/002539 (login) |
| BN3D-002536 | Popeye el Marino – Urban Vibes (Multipart No AMS) | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/popeye-el-marino-urban-vibes-multipart-no-ams__BN3D-002536.jpg | https://blacknet3d.com/api/library/download/002536 (login) |
| BN3D-002533 | Estante de ataúd espeluznante |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/estante-de-ataud-espeluznante__BN3D-002533.jpg | https://blacknet3d.com/api/library/download/002533 (login) |
| BN3D-002532 | Cajas de repostería de Maries Button |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cajas-de-reposteria-de-maries-button__BN3D-002532.jpg | https://blacknet3d.com/api/library/download/002532 (login) |
| BN3D-002529 | Reptil |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/reptil__BN3D-002529.jpg | https://blacknet3d.com/api/library/download/002529 (login) |
| BN3D-002528 | Sonya Blade |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/sonya-blade__BN3D-002528.jpg | https://blacknet3d.com/api/library/download/002528 (login) |
| BN3D-002527 | Kitana |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/kitana__BN3D-002527.jpg | https://blacknet3d.com/api/library/download/002527 (login) |
| BN3D-002526 | Jax Briggs |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/jax-briggs__BN3D-002526.jpg | https://blacknet3d.com/api/library/download/002526 (login) |
| BN3D-002525 | Aura Mini Drawers |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/aura-mini-drawers__BN3D-002525.jpg | https://blacknet3d.com/api/library/download/002525 (login) |
| BN3D-002524 | Spioniro Golubiro juguete articulado |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/spioniro-golubiro-juguete-articulado__BN3D-002524.jpg | https://blacknet3d.com/api/library/download/002524 (login) |
| BN3D-002523 | Rocky |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/rocky__BN3D-002523.jpg | https://blacknet3d.com/api/library/download/002523 (login) |
| BN3D-002522 | Daisy |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/daisy__BN3D-002522.jpg | https://blacknet3d.com/api/library/download/002522 (login) |
| BN3D-002521 | Walter White |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/walter-white__BN3D-002521.jpg | https://blacknet3d.com/api/library/download/002521 (login) |
| BN3D-002520 | São Miguel Arcángel — 2 prancha |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/sao-miguel-arcangel-2-prancha__BN3D-002520.jpg | https://blacknet3d.com/api/library/download/002520 (login) |
| BN3D-002519 | Mani Dock Max |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mani-dock-max__BN3D-002519.jpg | https://blacknet3d.com/api/library/download/002519 (login) |
| BN3D-002518 | São Miguel |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/sao-miguel__BN3D-002518.jpg | https://blacknet3d.com/api/library/download/002518 (login) |
| BN3D-002517 | Archangel Pre Supported |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/archangel-pre-supported__BN3D-002517.jpg | https://blacknet3d.com/api/library/download/002517 (login) |
| BN3D-002516 | Nepheli Loux de Elden Ring |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/nepheli-loux-de-elden-ring__BN3D-002516.jpg | https://blacknet3d.com/api/library/download/002516 (login) |
| BN3D-002514 | Pato de goma especial |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pato-de-goma-especial__BN3D-002514.jpg | https://blacknet3d.com/api/library/download/002514 (login) |
| BN3D-002510 | Messi No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/messi-no-ams__BN3D-002510.jpg | https://blacknet3d.com/api/library/download/002510 (login) |
| BN3D-002507 | Banannife V2 completo con hoja actualizada |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/banannife-v2-completo-con-hoja-actualizada__BN3D-002507.jpg | https://blacknet3d.com/api/library/download/002507 (login) |
| BN3D-002506 | XBOX CICCA |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/xbox-cicca__BN3D-002506.jpg | https://blacknet3d.com/api/library/download/002506 (login) |
| BN3D-002505 | Rambo Warzone soporte para control |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/rambo-warzone-soporte-para-control__BN3D-002505.jpg | https://blacknet3d.com/api/library/download/002505 (login) |
| BN3D-002504 | Linternas Power Battery |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/linternas-power-battery__BN3D-002504.jpg | https://blacknet3d.com/api/library/download/002504 (login) |
| BN3D-002503 | Soporte para volante, control y auriculares |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-volante-control-y-auriculares__BN3D-002503.jpg | https://blacknet3d.com/api/library/download/002503 (login) |
| BN3D-002502 | Máscara Seth Rollings |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mascara-seth-rollings__BN3D-002502.jpg | https://blacknet3d.com/api/library/download/002502 (login) |
| BN3D-002501 | Hades |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/hades__BN3D-002501.jpg | https://blacknet3d.com/api/library/download/002501 (login) |
| BN3D-002500 | Zeus |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/zeus__BN3D-002500.jpg | https://blacknet3d.com/api/library/download/002500 (login) |
| BN3D-002499 | Poseidón |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/poseidon__BN3D-002499.jpg | https://blacknet3d.com/api/library/download/002499 (login) |
| BN3D-002498 | Atenea |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/atenea__BN3D-002498.jpg | https://blacknet3d.com/api/library/download/002498 (login) |
| BN3D-002497 | Ares |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/ares__BN3D-002497.jpg | https://blacknet3d.com/api/library/download/002497 (login) |
| BN3D-002496 | Aphrodite |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/aphrodite__BN3D-002496.jpg | https://blacknet3d.com/api/library/download/002496 (login) |
| BN3D-002495 | Bicicleta de pista |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bicicleta-de-pista__BN3D-002495.jpg | https://blacknet3d.com/api/library/download/002495 (login) |
| BN3D-002494 | Flash Kingdom Come Escultura |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/flash-kingdom-come-escultura__BN3D-002494.jpg | https://blacknet3d.com/api/library/download/002494 (login) |
| BN3D-002488 | Soporte para control Snake |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-control-snake__BN3D-002488.jpg | https://blacknet3d.com/api/library/download/002488 (login) |
| BN3D-002484 | Brook |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/brook__BN3D-002484.jpg | https://blacknet3d.com/api/library/download/002484 (login) |
| BN3D-002483 | Patolino No AMS Multi-Part | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/patolino-no-ams-multi-part__BN3D-002483.jpg | https://blacknet3d.com/api/library/download/002483 (login) |
| BN3D-002479 | Dinosaurio flexible y cute sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/dinosaurio-flexible-y-cute-sin-ams__BN3D-002479.jpg | https://blacknet3d.com/api/library/download/002479 (login) |
| BN3D-002472 | Sailor Moon |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/sailor-moon__BN3D-002472.jpg | https://blacknet3d.com/api/library/download/002472 (login) |
| BN3D-002471 | Cíclope Astonishing X-Men con escultura de cabeza alternativa |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/ciclope-astonishing-x-men-con-escultura-de-cabeza-alternativa__BN3D-002471.jpg | https://blacknet3d.com/api/library/download/002471 (login) |
| BN3D-002470 | Kat de Gravity Rush |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/kat-de-gravity-rush__BN3D-002470.jpg | https://blacknet3d.com/api/library/download/002470 (login) |
| BN3D-002468 | Pack 36 — Clickers lindos |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pack-36-clickers-lindos__BN3D-002468.jpg | https://blacknet3d.com/api/library/download/002468 (login) |
| BN3D-002466 | Zenitsu de Kimetsu no Yaiba |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/zenitsu-de-kimetsu-no-yaiba__BN3D-002466.jpg | https://blacknet3d.com/api/library/download/002466 (login) |
| BN3D-002465 | Zootopia |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/zootopia__BN3D-002465.jpg | https://blacknet3d.com/api/library/download/002465 (login) |
| BN3D-002464 | Ranger blanco |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/ranger-blanco__BN3D-002464.jpg | https://blacknet3d.com/api/library/download/002464 (login) |
| BN3D-002462 | Escultura de Ciri de The Witcher 3 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/escultura-de-ciri-de-the-witcher-3__BN3D-002462.jpg | https://blacknet3d.com/api/library/download/002462 (login) |
| BN3D-002460 | Bar de Ramen de Tokio — Mini Lámpara Diorama |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bar-de-ramen-de-tokio-mini-lampara-diorama__BN3D-002460.jpg | https://blacknet3d.com/api/library/download/002460 (login) |
| BN3D-002459 | Caja de luz BLEACH |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/caja-de-luz-bleach__BN3D-002459.jpg | https://blacknet3d.com/api/library/download/002459 (login) |
| BN3D-002458 | Caja de luz Cazador de Demonios con carcasa trasera independiente |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/caja-de-luz-cazador-de-demonios-con-carcasa-trasera-independiente__BN3D-002458.jpg | https://blacknet3d.com/api/library/download/002458 (login) |
| BN3D-002455 | Caja de luz sónica |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/caja-de-luz-sonica__BN3D-002455.jpg | https://blacknet3d.com/api/library/download/002455 (login) |
| BN3D-002451 | Estrella sensorial expandible con asas |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/estrella-sensorial-expandible-con-asas__BN3D-002451.jpg | https://blacknet3d.com/api/library/download/002451 (login) |
| BN3D-002450 | Estrella sensorial fidget |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/estrella-sensorial-fidget__BN3D-002450.jpg | https://blacknet3d.com/api/library/download/002450 (login) |
| BN3D-002447 | KPop Cazadores de Demonios — Clicker Inquieto — Huntrix |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/kpop-cazadores-de-demonios-clicker-inquieto-huntrix__BN3D-002447.jpg | https://blacknet3d.com/api/library/download/002447 (login) |
| BN3D-002446 | KPop Demon Hunters — lámpara de sombras |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/kpop-demon-hunters-lampara-de-sombras__BN3D-002446.jpg | https://blacknet3d.com/api/library/download/002446 (login) |
| BN3D-002439 | Lámpara de Sombra LED Neo Tokyo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-sombra-led-neo-tokyo__BN3D-002439.jpg | https://blacknet3d.com/api/library/download/002439 (login) |
| BN3D-002437 | Lámpara de sombra de Mi vecino Totoro |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-sombra-de-mi-vecino-totoro__BN3D-002437.jpg | https://blacknet3d.com/api/library/download/002437 (login) |
| BN3D-002436 | Lámpara del Compacto de Crisis de Sailor Moon |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-del-compacto-de-crisis-de-sailor-moon__BN3D-002436.jpg | https://blacknet3d.com/api/library/download/002436 (login) |
| BN3D-002427 | No Face — Studio Ghibli — Clicker Inquieto |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/no-face-studio-ghibli-clicker-inquieto__BN3D-002427.jpg | https://blacknet3d.com/api/library/download/002427 (login) |
| BN3D-002423 | Paquete de clickers de sushi |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/paquete-de-clickers-de-sushi__BN3D-002423.jpg | https://blacknet3d.com/api/library/download/002423 (login) |
| BN3D-002416 | Vasos de La casa de Gabby |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/vasos-de-la-casa-de-gabby__BN3D-002416.jpg | https://blacknet3d.com/api/library/download/002416 (login) |
| BN3D-002415 | BT21 SHOOKY vasos |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bt21-shooky-vasos__BN3D-002415.jpg | https://blacknet3d.com/api/library/download/002415 (login) |
| BN3D-002413 | Gambit a tamaño real |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/gambit-a-tamano-real__BN3D-002413.jpg | https://blacknet3d.com/api/library/download/002413 (login) |
| BN3D-002412 | Pirate King Card |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pirate-king-card__BN3D-002412.jpg | https://blacknet3d.com/api/library/download/002412 (login) |
| BN3D-002411 | Poster de Halo 3 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/poster-de-halo-3__BN3D-002411.jpg | https://blacknet3d.com/api/library/download/002411 (login) |
| BN3D-002410 | Organizador de baño tipo 3 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/organizador-de-bano-tipo-3__BN3D-002410.jpg | https://blacknet3d.com/api/library/download/002410 (login) |
| BN3D-002406 | Llaveros magnéticos Better Together (cerdos) |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/llaveros-magneticos-better-together-cerdos__BN3D-002406.jpg | https://blacknet3d.com/api/library/download/002406 (login) |
| BN3D-002403 | Torre modular de almacenamiento estilo Japandi |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/torre-modular-de-almacenamiento-estilo-japandi__BN3D-002403.jpg | https://blacknet3d.com/api/library/download/002403 (login) |
| BN3D-002401 | Kakashi fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/kakashi-fan-art-no-ams-multiparts__BN3D-002401.jpg | https://blacknet3d.com/api/library/download/002401 (login) |
| BN3D-002400 | Freezer fan art sin AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/freezer-fan-art-sin-ams-multiparts__BN3D-002400.jpg | https://blacknet3d.com/api/library/download/002400 (login) |
| BN3D-002398 | Space Marine Dummy 13 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/space-marine-dummy-13__BN3D-002398.jpg | https://blacknet3d.com/api/library/download/002398 (login) |
| BN3D-002397 | Cyclops de 6 pulgadas |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cyclops-de-6-pulgadas__BN3D-002397.jpg | https://blacknet3d.com/api/library/download/002397 (login) |
| BN3D-002396 | Pingüinos |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pinguinos__BN3D-002396.jpg | https://blacknet3d.com/api/library/download/002396 (login) |
| BN3D-002395 | Backpack Buddies Clickers |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/backpack-buddies-clickers__BN3D-002395.jpg | https://blacknet3d.com/api/library/download/002395 (login) |
| BN3D-002394 | Zero de Mega Man |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/zero-de-mega-man__BN3D-002394.jpg | https://blacknet3d.com/api/library/download/002394 (login) |
| BN3D-002388 | Vaso Jack y Sally |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/vaso-jack-y-sally__BN3D-002388.jpg | https://blacknet3d.com/api/library/download/002388 (login) |
| BN3D-002385 | Cerbero |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cerbero__BN3D-002385.jpg | https://blacknet3d.com/api/library/download/002385 (login) |
| BN3D-002382 | Hellboy |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/hellboy__BN3D-002382.jpg | https://blacknet3d.com/api/library/download/002382 (login) |
| BN3D-002380 | Mary Jane de E.S Monster |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mary-jane-de-e-s-monster__BN3D-002380.jpg | https://blacknet3d.com/api/library/download/002380 (login) |
| BN3D-002379 | Ada Wong 200 mm |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/ada-wong-200-mm__BN3D-002379.jpg | https://blacknet3d.com/api/library/download/002379 (login) |
| BN3D-002378 | Mavis Dracula 2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mavis-dracula-2__BN3D-002378.jpg | https://blacknet3d.com/api/library/download/002378 (login) |
| BN3D-002376 | Magneto Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/magneto-chibi__BN3D-002376.jpg | https://blacknet3d.com/api/library/download/002376 (login) |
| BN3D-002373 | Dr Doom |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/dr-doom__BN3D-002373.jpg | https://blacknet3d.com/api/library/download/002373 (login) |
| BN3D-002372 | Thor Love and Thunder |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/thor-love-and-thunder__BN3D-002372.jpg | https://blacknet3d.com/api/library/download/002372 (login) |
| BN3D-002371 | Hellboy Girl |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/hellboy-girl__BN3D-002371.jpg | https://blacknet3d.com/api/library/download/002371 (login) |
| BN3D-002367 | Profesor Xavier |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/profesor-xavier__BN3D-002367.jpg | https://blacknet3d.com/api/library/download/002367 (login) |
| BN3D-002364 | Daffy Duck con pelota de básquet |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/daffy-duck-con-pelota-de-basquet__BN3D-002364.jpg | https://blacknet3d.com/api/library/download/002364 (login) |
| BN3D-002362 | Lámpara de mesa robot mecha |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-mesa-robot-mecha__BN3D-002362.jpg | https://blacknet3d.com/api/library/download/002362 (login) |
| BN3D-002358 | Gwenpool chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/gwenpool-chibi__BN3D-002358.jpg | https://blacknet3d.com/api/library/download/002358 (login) |
| BN3D-002356 | Porta lata enfriador estándar 12 oz versión con logo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/porta-lata-enfriador-estandar-12-oz-version-con-logo__BN3D-002356.jpg | https://blacknet3d.com/api/library/download/002356 (login) |
| BN3D-002355 | Soporte para control de TV |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-control-de-tv__BN3D-002355.jpg | https://blacknet3d.com/api/library/download/002355 (login) |
| BN3D-002351 | Lámpara de bola en marco |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-bola-en-marco__BN3D-002351.jpg | https://blacknet3d.com/api/library/download/002351 (login) |
| BN3D-002350 | Lámpara Death Star — Ikea Fado 17 cm |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-death-star-ikea-fado-17-cm__BN3D-002350.jpg | https://blacknet3d.com/api/library/download/002350 (login) |
| BN3D-002349 | grifo y lámpara |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/grifo-y-lampara__BN3D-002349.jpg | https://blacknet3d.com/api/library/download/002349 (login) |
| BN3D-002347 | Caldero clicker de hueso y ojo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/caldero-clicker-de-hueso-y-ojo__BN3D-002347.jpg | https://blacknet3d.com/api/library/download/002347 (login) |
| BN3D-002346 | Clicker Estrella |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/clicker-estrella__BN3D-002346.jpg | https://blacknet3d.com/api/library/download/002346 (login) |
| BN3D-002344 | Penny Wise |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/penny-wise__BN3D-002344.jpg | https://blacknet3d.com/api/library/download/002344 (login) |
| BN3D-002342 | Jigsaw CWP |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/jigsaw-cwp__BN3D-002342.jpg | https://blacknet3d.com/api/library/download/002342 (login) |
| BN3D-002341 | Reptile de Mortal Kombat, multiparto, sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/reptile-de-mortal-kombat-multiparto-sin-ams__BN3D-002341.jpg | https://blacknet3d.com/api/library/download/002341 (login) |
| BN3D-002339 | Arnold Schwarzenegger Commando 1985 Multipart No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/arnold-schwarzenegger-commando-1985-multipart-no-ams__BN3D-002339.jpg | https://blacknet3d.com/api/library/download/002339 (login) |
| BN3D-002338 | Sheeva MK multipart sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/sheeva-mk-multipart-sin-ams__BN3D-002338.jpg | https://blacknet3d.com/api/library/download/002338 (login) |
| BN3D-002337 | Liu Kang Mortal Kombat Fan Art Multipart No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/liu-kang-mortal-kombat-fan-art-multipart-no-ams__BN3D-002337.jpg | https://blacknet3d.com/api/library/download/002337 (login) |
| BN3D-002333 | Snoop Dogg |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/snoop-dogg__BN3D-002333.jpg | https://blacknet3d.com/api/library/download/002333 (login) |
| BN3D-002330 | Billy the Doll |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/billy-the-doll__BN3D-002330.jpg | https://blacknet3d.com/api/library/download/002330 (login) |
| BN3D-002329 | Adaptador de ducha para botella |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/adaptador-de-ducha-para-botella__BN3D-002329.jpg | https://blacknet3d.com/api/library/download/002329 (login) |
| BN3D-002328 | Subzero Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/subzero-chibi__BN3D-002328.jpg | https://blacknet3d.com/api/library/download/002328 (login) |
| BN3D-002327 | Máscara |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mascara__BN3D-002327.jpg | https://blacknet3d.com/api/library/download/002327 (login) |
| BN3D-002320 | Soporte ajustable para teléfono Gen2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-ajustable-para-telefono-gen2__BN3D-002320.jpg | https://blacknet3d.com/api/library/download/002320 (login) |
| BN3D-002317 | Olive Oyl Peaky Blinders No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/olive-oyl-peaky-blinders-no-ams-multiparts__BN3D-002317.jpg | https://blacknet3d.com/api/library/download/002317 (login) |
| BN3D-002316 | Pepe Le Pew: edición romántica eterna sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/pepe-le-pew-edicion-romantica-eterna-sin-ams__BN3D-002316.jpg | https://blacknet3d.com/api/library/download/002316 (login) |
| BN3D-002314 | La monja fan art No AMS multipiezas | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/la-monja-fan-art-no-ams-multipiezas__BN3D-002314.jpg | https://blacknet3d.com/api/library/download/002314 (login) |
| BN3D-002313 | Rocko's Modern Life |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/rocko-s-modern-life__BN3D-002313.jpg | https://blacknet3d.com/api/library/download/002313 (login) |
| BN3D-002312 | bandeja para esponja y perfil |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bandeja-para-esponja-y-perfil__BN3D-002312.jpg | https://blacknet3d.com/api/library/download/002312 (login) |
| BN3D-002307 | Fabricante de burbujas y serpiente |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/fabricante-de-burbujas-y-serpiente__BN3D-002307.jpg | https://blacknet3d.com/api/library/download/002307 (login) |
| BN3D-002305 | Pájaro Loco |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pajaro-loco__BN3D-002305.jpg | https://blacknet3d.com/api/library/download/002305 (login) |
| BN3D-002304 | Pantera Rosa |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pantera-rosa__BN3D-002304.jpg | https://blacknet3d.com/api/library/download/002304 (login) |
| BN3D-002303 | Papá Pitufo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/papa-pitufo__BN3D-002303.jpg | https://blacknet3d.com/api/library/download/002303 (login) |
| BN3D-002299 | Peter Griffin |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/peter-griffin__BN3D-002299.jpg | https://blacknet3d.com/api/library/download/002299 (login) |
| BN3D-002294 | Pinky y Cerebro |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pinky-y-cerebro__BN3D-002294.jpg | https://blacknet3d.com/api/library/download/002294 (login) |
| BN3D-002292 | Pitufina — Pitufos |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pitufina-pitufos__BN3D-002292.jpg | https://blacknet3d.com/api/library/download/002292 (login) |
| BN3D-002291 | Pitufo Bebé |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pitufo-bebe__BN3D-002291.jpg | https://blacknet3d.com/api/library/download/002291 (login) |
| BN3D-002290 | Pitufo Filósofo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pitufo-filosofo__BN3D-002290.jpg | https://blacknet3d.com/api/library/download/002290 (login) |
| BN3D-002289 | Pitufo Forzudo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pitufo-forzudo__BN3D-002289.jpg | https://blacknet3d.com/api/library/download/002289 (login) |
| BN3D-002286 | Popeye el Marino |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/popeye-el-marino__BN3D-002286.jpg | https://blacknet3d.com/api/library/download/002286 (login) |
| BN3D-002285 | Princesa Peach |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/princesa-peach__BN3D-002285.jpg | https://blacknet3d.com/api/library/download/002285 (login) |
| BN3D-002284 | Príncipe Guerrero Adam |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/principe-guerrero-adam__BN3D-002284.jpg | https://blacknet3d.com/api/library/download/002284 (login) |
| BN3D-002278 | Shadow the Hedgehog |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/shadow-the-hedgehog__BN3D-002278.jpg | https://blacknet3d.com/api/library/download/002278 (login) |
| BN3D-002271 | Spyro el dragón |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/spyro-el-dragon__BN3D-002271.jpg | https://blacknet3d.com/api/library/download/002271 (login) |
| BN3D-002270 | Sr. Increíble y Jack-Jack |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/sr-increible-y-jack-jack__BN3D-002270.jpg | https://blacknet3d.com/api/library/download/002270 (login) |
| BN3D-002264 | Tails |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/tails__BN3D-002264.jpg | https://blacknet3d.com/api/library/download/002264 (login) |
| BN3D-002263 | Taz como Flash |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/taz-como-flash__BN3D-002263.jpg | https://blacknet3d.com/api/library/download/002263 (login) |
| BN3D-002261 | THOR |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/thor__BN3D-002261.jpg | https://blacknet3d.com/api/library/download/002261 (login) |
| BN3D-002260 | Tío Gilito |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/tio-gilito__BN3D-002260.jpg | https://blacknet3d.com/api/library/download/002260 (login) |
| BN3D-002253 | Wile E. Coyote |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/wile-e-coyote__BN3D-002253.jpg | https://blacknet3d.com/api/library/download/002253 (login) |
| BN3D-002247 | Fruta del Diablo — Lámpara Gura Gura no mi |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/fruta-del-diablo-lampara-gura-gura-no-mi__BN3D-002247.jpg | https://blacknet3d.com/api/library/download/002247 (login) |
| BN3D-002245 | Lámpara de anime |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-anime__BN3D-002245.jpg | https://blacknet3d.com/api/library/download/002245 (login) |
| BN3D-002241 | Lámpara de sombra LED de anime |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-sombra-led-de-anime__BN3D-002241.jpg | https://blacknet3d.com/api/library/download/002241 (login) |
| BN3D-002240 | Lámpara de sombrero de paja |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-sombrero-de-paja__BN3D-002240.jpg | https://blacknet3d.com/api/library/download/002240 (login) |
| BN3D-002236 | Lámpara LED modular KUMIKO |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-led-modular-kumiko__BN3D-002236.jpg | https://blacknet3d.com/api/library/download/002236 (login) |
| BN3D-002229 | Cartera Cyber Slim |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cartera-cyber-slim__BN3D-002229.jpg | https://blacknet3d.com/api/library/download/002229 (login) |
| BN3D-002227 | Fruta del diablo Gomu Gomu no Mi lámpara |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/fruta-del-diablo-gomu-gomu-no-mi-lampara__BN3D-002227.jpg | https://blacknet3d.com/api/library/download/002227 (login) |
| BN3D-002226 | Fruta del diablo — Lámpara Mera Mera no Mi |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/fruta-del-diablo-lampara-mera-mera-no-mi__BN3D-002226.jpg | https://blacknet3d.com/api/library/download/002226 (login) |
| BN3D-002220 | serie de llaveros con diseño de corte manga |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/serie-de-llaveros-con-diseno-de-corte-manga__BN3D-002220.jpg | https://blacknet3d.com/api/library/download/002220 (login) |
| BN3D-002215 | SID |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/sid__BN3D-002215.jpg | https://blacknet3d.com/api/library/download/002215 (login) |
| BN3D-002214 | Snoopy The PeaceMaker |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/snoopy-the-peacemaker__BN3D-002214.jpg | https://blacknet3d.com/api/library/download/002214 (login) |
| BN3D-002203 | John Wick |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/john-wick__BN3D-002203.jpg | https://blacknet3d.com/api/library/download/002203 (login) |
| BN3D-002201 | Nejire |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/nejire__BN3D-002201.jpg | https://blacknet3d.com/api/library/download/002201 (login) |
| BN3D-002197 | Dungeon Explorer |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/dungeon-explorer__BN3D-002197.jpg | https://blacknet3d.com/api/library/download/002197 (login) |
| BN3D-002192 | Mirio |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mirio__BN3D-002192.jpg | https://blacknet3d.com/api/library/download/002192 (login) |
| BN3D-002184 | Kefla 1-6 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/kefla-1-6__BN3D-002184.jpg | https://blacknet3d.com/api/library/download/002184 (login) |
| BN3D-002178 | Cell segunda forma busto |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cell-segunda-forma-busto__BN3D-002178.jpg | https://blacknet3d.com/api/library/download/002178 (login) |
| BN3D-002176 | North Kaio-Sama |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/north-kaio-sama__BN3D-002176.jpg | https://blacknet3d.com/api/library/download/002176 (login) |
| BN3D-002173 | Ten Shin Han |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/ten-shin-han__BN3D-002173.jpg | https://blacknet3d.com/api/library/download/002173 (login) |
| BN3D-002172 | Supremo Kaio Shin |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/supremo-kaio-shin__BN3D-002172.jpg | https://blacknet3d.com/api/library/download/002172 (login) |
| BN3D-002169 | Videl en bicicleta |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/videl-en-bicicleta__BN3D-002169.jpg | https://blacknet3d.com/api/library/download/002169 (login) |
| BN3D-002168 | ZURG 2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/zurg-2__BN3D-002168.jpg | https://blacknet3d.com/api/library/download/002168 (login) |
| BN3D-002167 | Gundam Card |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/gundam-card__BN3D-002167.jpg | https://blacknet3d.com/api/library/download/002167 (login) |
| BN3D-002166 | Bills |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bills__BN3D-002166.jpg | https://blacknet3d.com/api/library/download/002166 (login) |
| BN3D-002163 | Scrooge McDuck Peaky Blinders Multipart No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/scrooge-mcduck-peaky-blinders-multipart-no-ams__BN3D-002163.jpg | https://blacknet3d.com/api/library/download/002163 (login) |
| BN3D-002162 | Estuche encendedor Nokia |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/estuche-encendedor-nokia__BN3D-002162.jpg | https://blacknet3d.com/api/library/download/002162 (login) |
| BN3D-002160 | Jessica Venom |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/jessica-venom__BN3D-002160.jpg | https://blacknet3d.com/api/library/download/002160 (login) |
| BN3D-002156 | Shenlong No AMS 20 cm | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/shenlong-no-ams-20-cm__BN3D-002156.jpg | https://blacknet3d.com/api/library/download/002156 (login) |
| BN3D-002155 | Daffy Duck Jason |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/daffy-duck-jason__BN3D-002155.jpg | https://blacknet3d.com/api/library/download/002155 (login) |
| BN3D-002153 | Angry Birds set completo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/angry-birds-set-completo__BN3D-002153.jpg | https://blacknet3d.com/api/library/download/002153 (login) |
| BN3D-002150 | Tom Holland |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/tom-holland__BN3D-002150.jpg | https://blacknet3d.com/api/library/download/002150 (login) |
| BN3D-002131 | Porta latas enfriador 500 y 330 ml |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/porta-latas-enfriador-500-y-330-ml__BN3D-002131.jpg | https://blacknet3d.com/api/library/download/002131 (login) |
| BN3D-002129 | Goofy Hip-Hop Urban Vibes |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/goofy-hip-hop-urban-vibes__BN3D-002129.jpg | https://blacknet3d.com/api/library/download/002129 (login) |
| BN3D-002125 | Sanji |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/sanji__BN3D-002125.jpg | https://blacknet3d.com/api/library/download/002125 (login) |
| BN3D-002123 | Pocahontas |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pocahontas__BN3D-002123.jpg | https://blacknet3d.com/api/library/download/002123 (login) |
| BN3D-002121 | Cubo rompecabezas 3x3 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cubo-rompecabezas-3x3__BN3D-002121.jpg | https://blacknet3d.com/api/library/download/002121 (login) |
| BN3D-002120 | Honeycomb Puzzle nivel 2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/honeycomb-puzzle-nivel-2__BN3D-002120.jpg | https://blacknet3d.com/api/library/download/002120 (login) |
| BN3D-002118 | Plantilla para bullet journal pack 5 |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/plantilla-para-bullet-journal-pack-5__BN3D-002118.jpg | https://blacknet3d.com/api/library/download/002118 (login) |
| BN3D-002117 | Pink Panther |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pink-panther__BN3D-002117.jpg | https://blacknet3d.com/api/library/download/002117 (login) |
| BN3D-002116 | Pinocho |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pinocho__BN3D-002116.jpg | https://blacknet3d.com/api/library/download/002116 (login) |
| BN3D-002114 | Michael Jackson – Thriller Move |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/michael-jackson-thriller-move__BN3D-002114.jpg | https://blacknet3d.com/api/library/download/002114 (login) |
| BN3D-002113 | Ozzy Osbourne para pintar |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/ozzy-osbourne-para-pintar__BN3D-002113.jpg | https://blacknet3d.com/api/library/download/002113 (login) |
| BN3D-002111 | Capivara bailarina |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/capivara-bailarina__BN3D-002111.jpg | https://blacknet3d.com/api/library/download/002111 (login) |
| BN3D-002108 | Minions UFO |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/minions-ufo__BN3D-002108.jpg | https://blacknet3d.com/api/library/download/002108 (login) |
| BN3D-002105 | Woody |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/woody__BN3D-002105.jpg | https://blacknet3d.com/api/library/download/002105 (login) |
| BN3D-002102 | Soporte magnético para tesoura |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-magnetico-para-tesoura__BN3D-002102.jpg | https://blacknet3d.com/api/library/download/002102 (login) |
| BN3D-002100 | Rosario Fidget |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rosario-fidget__BN3D-002100.jpg | https://blacknet3d.com/api/library/download/002100 (login) |
| BN3D-002095 | Pokémos Click |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pokemos-click__BN3D-002095.jpg | https://blacknet3d.com/api/library/download/002095 (login) |
| BN3D-002089 | Casco de Cubone |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-de-cubone__BN3D-002089.jpg | https://blacknet3d.com/api/library/download/002089 (login) |
| BN3D-002082 | Minions Stuart Hot Tub Fever |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/minions-stuart-hot-tub-fever__BN3D-002082.jpg | https://blacknet3d.com/api/library/download/002082 (login) |
| BN3D-002079 | Majin Boo 1-6 con soporte |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/majin-boo-1-6-con-soporte__BN3D-002079.jpg | https://blacknet3d.com/api/library/download/002079 (login) |
| BN3D-002077 | Sunfire |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sunfire__BN3D-002077.jpg | https://blacknet3d.com/api/library/download/002077 (login) |
| BN3D-002076 | Soldado Hydra femenina a escala 1:12 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soldado-hydra-femenina-a-escala-1-12__BN3D-002076.jpg | https://blacknet3d.com/api/library/download/002076 (login) |
| BN3D-002075 | Nova classic |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/nova-classic__BN3D-002075.jpg | https://blacknet3d.com/api/library/download/002075 (login) |
| BN3D-002074 | Moon Knight clásico |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/moon-knight-clasico__BN3D-002074.jpg | https://blacknet3d.com/api/library/download/002074 (login) |
| BN3D-002073 | Sentry |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sentry__BN3D-002073.jpg | https://blacknet3d.com/api/library/download/002073 (login) |
| BN3D-002071 | Winter Soldier |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/winter-soldier__BN3D-002071.jpg | https://blacknet3d.com/api/library/download/002071 (login) |
| BN3D-002070 | Leyendas de la garra oscura |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/leyendas-de-la-garra-oscura__BN3D-002070.jpg | https://blacknet3d.com/api/library/download/002070 (login) |
| BN3D-002069 | Magik Darkchilde |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/magik-darkchilde__BN3D-002069.jpg | https://blacknet3d.com/api/library/download/002069 (login) |
| BN3D-002068 | Cabeza de molde maestro |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cabeza-de-molde-maestro__BN3D-002068.jpg | https://blacknet3d.com/api/library/download/002068 (login) |
| BN3D-002062 | Metal Slug — Ichimonji Hyakutaro |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/metal-slug-ichimonji-hyakutaro__BN3D-002062.jpg | https://blacknet3d.com/api/library/download/002062 (login) |
| BN3D-002061 | Metal Slug — Eri Kasamoto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/metal-slug-eri-kasamoto__BN3D-002061.jpg | https://blacknet3d.com/api/library/download/002061 (login) |
| BN3D-002060 | Metal Slug — Fio Germi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/metal-slug-fio-germi__BN3D-002060.jpg | https://blacknet3d.com/api/library/download/002060 (login) |
| BN3D-002059 | Metal Slug — Tarma Roving |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/metal-slug-tarma-roving__BN3D-002059.jpg | https://blacknet3d.com/api/library/download/002059 (login) |
| BN3D-002058 | Metal Slug — Marco Rossi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/metal-slug-marco-rossi__BN3D-002058.jpg | https://blacknet3d.com/api/library/download/002058 (login) |
| BN3D-002057 | Crash |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/crash__BN3D-002057.jpg | https://blacknet3d.com/api/library/download/002057 (login) |
| BN3D-002056 | Lara Croft 2 Figuras Sharehammer Plus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lara-croft-2-figuras-sharehammer-plus__BN3D-002056.jpg | https://blacknet3d.com/api/library/download/002056 (login) |
| BN3D-002055 | Psycho — Figuras Chibi Land |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/psycho-figuras-chibi-land__BN3D-002055.jpg | https://blacknet3d.com/api/library/download/002055 (login) |
| BN3D-002053 | Bee figures Crash Bandicoot |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bee-figures-crash-bandicoot__BN3D-002053.jpg | https://blacknet3d.com/api/library/download/002053 (login) |
| BN3D-002048 | Busto de Zoro |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/busto-de-zoro__BN3D-002048.jpg | https://blacknet3d.com/api/library/download/002048 (login) |
| BN3D-002043 | Cañón de aire y presión |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/canon-de-aire-y-presion__BN3D-002043.jpg | https://blacknet3d.com/api/library/download/002043 (login) |
| BN3D-002042 | Scouts Knots |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/scouts-knots__BN3D-002042.jpg | https://blacknet3d.com/api/library/download/002042 (login) |
| BN3D-002041 | Contador mecánico de 9999 con rueda de ajuste |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/contador-mecanico-de-9999-con-rueda-de-ajuste__BN3D-002041.jpg | https://blacknet3d.com/api/library/download/002041 (login) |
| BN3D-002040 | Uña en Crocs |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/una-en-crocs__BN3D-002040.jpg | https://blacknet3d.com/api/library/download/002040 (login) |
| BN3D-002039 | crocs |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/crocs__BN3D-002039.jpg | https://blacknet3d.com/api/library/download/002039 (login) |
| BN3D-002037 | Rascador de espalda modular con pata |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rascador-de-espalda-modular-con-pata__BN3D-002037.jpg | https://blacknet3d.com/api/library/download/002037 (login) |
| BN3D-002036 | Mezclador para taladro de múltiples tamaños |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mezclador-para-taladro-de-multiples-tamanos__BN3D-002036.jpg | https://blacknet3d.com/api/library/download/002036 (login) |
| BN3D-002035 | Anillo spinner con dado giratorio relajante |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/anillo-spinner-con-dado-giratorio-relajante__BN3D-002035.jpg | https://blacknet3d.com/api/library/download/002035 (login) |
| BN3D-002034 | PopEye All |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/popeye-all__BN3D-002034.jpg | https://blacknet3d.com/api/library/download/002034 (login) |
| BN3D-002030 | T-Rex Esqueleto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/t-rex-esqueleto__BN3D-002030.jpg | https://blacknet3d.com/api/library/download/002030 (login) |
| BN3D-002026 | Twisty Burger |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/twisty-burger__BN3D-002026.jpg | https://blacknet3d.com/api/library/download/002026 (login) |
| BN3D-002025 | SQUIRT RING |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/squirt-ring__BN3D-002025.jpg | https://blacknet3d.com/api/library/download/002025 (login) |
| BN3D-002024 | Jesus Stick AMS |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jesus-stick-ams__BN3D-002024.jpg | https://blacknet3d.com/api/library/download/002024 (login) |
| BN3D-002022 | Iglesia de ángel |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/iglesia-de-angel__BN3D-002022.jpg | https://blacknet3d.com/api/library/download/002022 (login) |
| BN3D-002021 | Jesús cruz |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jesus-cruz__BN3D-002021.jpg | https://blacknet3d.com/api/library/download/002021 (login) |
| BN3D-002020 | Kit de Nuestra Señora con placa completo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kit-de-nuestra-senora-con-placa-completo__BN3D-002020.jpg | https://blacknet3d.com/api/library/download/002020 (login) |
| BN3D-002019 | Sagrado Coração de Jesus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sagrado-coracao-de-jesus__BN3D-002019.jpg | https://blacknet3d.com/api/library/download/002019 (login) |
| BN3D-002018 | Estatua de la Virgen María como decoración religiosa y regalo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/estatua-de-la-virgen-maria-como-decoracion-religiosa-y-regalo__BN3D-002018.jpg | https://blacknet3d.com/api/library/download/002018 (login) |
| BN3D-002017 | Esqueleto flexible de dino en estilo urbano con ropa Rex |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/esqueleto-flexible-de-dino-en-estilo-urbano-con-ropa-rex__BN3D-002017.jpg | https://blacknet3d.com/api/library/download/002017 (login) |
| BN3D-002016 | Plutón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pluton__BN3D-002016.jpg | https://blacknet3d.com/api/library/download/002016 (login) |
| BN3D-002015 | Scrooge McDuck Peaky Blinders ChibiLand |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/scrooge-mcduck-peaky-blinders-chibiland__BN3D-002015.jpg | https://blacknet3d.com/api/library/download/002015 (login) |
| BN3D-002014 | Llaveros de anime |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llaveros-de-anime__BN3D-002014.jpg | https://blacknet3d.com/api/library/download/002014 (login) |
| BN3D-002010 | Seaside Haven |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/seaside-haven__BN3D-002010.jpg | https://blacknet3d.com/api/library/download/002010 (login) |
| BN3D-002009 | Caja de pañuelos SCULPTIS |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caja-de-panuelos-sculptis__BN3D-002009.jpg | https://blacknet3d.com/api/library/download/002009 (login) |
| BN3D-002005 | Vaso corto Kario |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vaso-corto-kario__BN3D-002005.jpg | https://blacknet3d.com/api/library/download/002005 (login) |
| BN3D-002004 | Vaso Kamso Wave |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vaso-kamso-wave__BN3D-002004.jpg | https://blacknet3d.com/api/library/download/002004 (login) |
| BN3D-002003 | Cascanueces saltando |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cascanueces-saltando__BN3D-002003.jpg | https://blacknet3d.com/api/library/download/002003 (login) |
| BN3D-002001 | Duende Pinehead |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/duende-pinehead__BN3D-002001.jpg | https://blacknet3d.com/api/library/download/002001 (login) |
| BN3D-002000 | Patience Tested |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/patience-tested__BN3D-002000.jpg | https://blacknet3d.com/api/library/download/002000 (login) |
| BN3D-001999 | Pandream |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pandream__BN3D-001999.jpg | https://blacknet3d.com/api/library/download/001999 (login) |
| BN3D-001998 | Pandown |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pandown__BN3D-001998.jpg | https://blacknet3d.com/api/library/download/001998 (login) |
| BN3D-001997 | Pandinner |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pandinner__BN3D-001997.jpg | https://blacknet3d.com/api/library/download/001997 (login) |
| BN3D-001996 | Pandarmony |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pandarmony__BN3D-001996.jpg | https://blacknet3d.com/api/library/download/001996 (login) |
| BN3D-001995 | Pandarcade |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pandarcade__BN3D-001995.jpg | https://blacknet3d.com/api/library/download/001995 (login) |
| BN3D-001994 | Lámpara de mesa Orb Warden |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-orb-warden__BN3D-001994.jpg | https://blacknet3d.com/api/library/download/001994 (login) |
| BN3D-001993 | Oni Zukaikotu Wa Enemy |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/oni-zukaikotu-wa-enemy__BN3D-001993.jpg | https://blacknet3d.com/api/library/download/001993 (login) |
| BN3D-001992 | Lámpara de mesa muñeco de nieve feliz |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-muneco-de-nieve-feliz__BN3D-001992.jpg | https://blacknet3d.com/api/library/download/001992 (login) |
| BN3D-001991 | Happy Egg |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/happy-egg__BN3D-001991.jpg | https://blacknet3d.com/api/library/download/001991 (login) |
| BN3D-001986 | Lámpara de proyección Halo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-proyeccion-halo__BN3D-001986.jpg | https://blacknet3d.com/api/library/download/001986 (login) |
| BN3D-001985 | Lámpara de mesa Guiding Light |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-guiding-light__BN3D-001985.jpg | https://blacknet3d.com/api/library/download/001985 (login) |
| BN3D-001984 | Granty |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/granty__BN3D-001984.jpg | https://blacknet3d.com/api/library/download/001984 (login) |
| BN3D-001983 | Goofy Egg |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/goofy-egg__BN3D-001983.jpg | https://blacknet3d.com/api/library/download/001983 (login) |
| BN3D-001982 | Lámpara de mesa Gnomedelabra |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-gnomedelabra__BN3D-001982.jpg | https://blacknet3d.com/api/library/download/001982 (login) |
| BN3D-001981 | Gnome Surprise |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gnome-surprise__BN3D-001981.jpg | https://blacknet3d.com/api/library/download/001981 (login) |
| BN3D-001980 | Ghoul Pop contenedor y fotocard |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ghoul-pop-contenedor-y-fotocard__BN3D-001980.jpg | https://blacknet3d.com/api/library/download/001980 (login) |
| BN3D-001979 | Gnomo GG |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gnomo-gg__BN3D-001979.jpg | https://blacknet3d.com/api/library/download/001979 (login) |
| BN3D-001978 | Corona de saludo de Frostys |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/corona-de-saludo-de-frostys__BN3D-001978.jpg | https://blacknet3d.com/api/library/download/001978 (login) |
| BN3D-001977 | Frost Rider |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/frost-rider__BN3D-001977.jpg | https://blacknet3d.com/api/library/download/001977 (login) |
| BN3D-001976 | Recuerdos enmarcados: marcos magnéticos para fotos |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/recuerdos-enmarcados-marcos-magneticos-para-fotos__BN3D-001976.jpg | https://blacknet3d.com/api/library/download/001976 (login) |
| BN3D-001975 | Mapache del bosque |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mapache-del-bosque__BN3D-001975.jpg | https://blacknet3d.com/api/library/download/001975 (login) |
| BN3D-001972 | Flexi Wyvern |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexi-wyvern__BN3D-001972.jpg | https://blacknet3d.com/api/library/download/001972 (login) |
| BN3D-001971 | Flexi Dragón No Muerto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexi-dragon-no-muerto__BN3D-001971.jpg | https://blacknet3d.com/api/library/download/001971 (login) |
| BN3D-001965 | Flexi Amphiptere |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexi-amphiptere__BN3D-001965.jpg | https://blacknet3d.com/api/library/download/001965 (login) |
| BN3D-001964 | Lámpara de mesa Flameborn |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-flameborn__BN3D-001964.jpg | https://blacknet3d.com/api/library/download/001964 (login) |
| BN3D-001963 | Péndulo Eye of Knowing |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pendulo-eye-of-knowing__BN3D-001963.jpg | https://blacknet3d.com/api/library/download/001963 (login) |
| BN3D-001961 | Lámpara de mesa Dragon Tempest |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-dragon-tempest__BN3D-001961.jpg | https://blacknet3d.com/api/library/download/001961 (login) |
| BN3D-001960 | Pulsera arnés Dragon Lord |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pulsera-arnes-dragon-lord__BN3D-001960.jpg | https://blacknet3d.com/api/library/download/001960 (login) |
| BN3D-001959 | Draconic Knight |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/draconic-knight__BN3D-001959.jpg | https://blacknet3d.com/api/library/download/001959 (login) |
| BN3D-001958 | Corona Doorlicious |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/corona-doorlicious__BN3D-001958.jpg | https://blacknet3d.com/api/library/download/001958 (login) |
| BN3D-001955 | Daiki, el sabio silencioso |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/daiki-el-sabio-silencioso__BN3D-001955.jpg | https://blacknet3d.com/api/library/download/001955 (login) |
| BN3D-001954 | Lámpara de mesa árbol de Navidad |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-arbol-de-navidad__BN3D-001954.jpg | https://blacknet3d.com/api/library/download/001954 (login) |
| BN3D-001953 | Huevo confiado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/huevo-confiado__BN3D-001953.jpg | https://blacknet3d.com/api/library/download/001953 (login) |
| BN3D-001952 | Claus el Eterno |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/claus-el-eterno__BN3D-001952.jpg | https://blacknet3d.com/api/library/download/001952 (login) |
| BN3D-001948 | Lámpara de mesa con faro cromado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-con-faro-cromado__BN3D-001948.jpg | https://blacknet3d.com/api/library/download/001948 (login) |
| BN3D-001947 | Lámpara de pared High Beams |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-pared-high-beams__BN3D-001947.jpg | https://blacknet3d.com/api/library/download/001947 (login) |
| BN3D-001945 | Vampiro clásico |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vampiro-clasico__BN3D-001945.jpg | https://blacknet3d.com/api/library/download/001945 (login) |
| BN3D-001944 | Estuche para AirPods Big Top |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/estuche-para-airpods-big-top__BN3D-001944.jpg | https://blacknet3d.com/api/library/download/001944 (login) |
| BN3D-001941 | Bonebreaker Shoulder Pad |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bonebreaker-shoulder-pad__BN3D-001941.jpg | https://blacknet3d.com/api/library/download/001941 (login) |
| BN3D-001940 | Casco Bonebreaker |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-bonebreaker__BN3D-001940.jpg | https://blacknet3d.com/api/library/download/001940 (login) |
| BN3D-001939 | Marco magnético para fotos Bloom |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/marco-magnetico-para-fotos-bloom__BN3D-001939.jpg | https://blacknet3d.com/api/library/download/001939 (login) |
| BN3D-001938 | Contenedor y fotocarta Berry Bright |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/contenedor-y-fotocarta-berry-bright__BN3D-001938.jpg | https://blacknet3d.com/api/library/download/001938 (login) |
| BN3D-001936 | Lámpara de piso Beacon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-piso-beacon__BN3D-001936.jpg | https://blacknet3d.com/api/library/download/001936 (login) |
| BN3D-001934 | Bárbaro vikingo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/barbaro-vikingo__BN3D-001934.jpg | https://blacknet3d.com/api/library/download/001934 (login) |
| BN3D-001933 | Soporte Bamboozle |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-bamboozle__BN3D-001933.jpg | https://blacknet3d.com/api/library/download/001933 (login) |
| BN3D-001932 | Ayumi, la guía iluminada |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ayumi-la-guia-iluminada__BN3D-001932.jpg | https://blacknet3d.com/api/library/download/001932 (login) |
| BN3D-001928 | Lámpara de mesa Aura |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-aura__BN3D-001928.jpg | https://blacknet3d.com/api/library/download/001928 (login) |
| BN3D-001927 | Arcane Core — Colgante |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/arcane-core-colgante__BN3D-001927.jpg | https://blacknet3d.com/api/library/download/001927 (login) |
| BN3D-001924 | Scrub Me Not |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/scrub-me-not__BN3D-001924.jpg | https://blacknet3d.com/api/library/download/001924 (login) |
| BN3D-001923 | Santy Claus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/santy-claus__BN3D-001923.jpg | https://blacknet3d.com/api/library/download/001923 (login) |
| BN3D-001922 | Corona de bienvenida de Santa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/corona-de-bienvenida-de-santa__BN3D-001922.jpg | https://blacknet3d.com/api/library/download/001922 (login) |
| BN3D-001921 | Bowl del gorro y snack de Santa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bowl-del-gorro-y-snack-de-santa__BN3D-001921.jpg | https://blacknet3d.com/api/library/download/001921 (login) |
| BN3D-001918 | Rudolph, guardián del trineo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rudolph-guardian-del-trineo__BN3D-001918.jpg | https://blacknet3d.com/api/library/download/001918 (login) |
| BN3D-001915 | Problema de rata |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/problema-de-rata__BN3D-001915.jpg | https://blacknet3d.com/api/library/download/001915 (login) |
| BN3D-001914 | Rantydeer |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rantydeer__BN3D-001914.jpg | https://blacknet3d.com/api/library/download/001914 (login) |
| BN3D-001913 | Radiant Crusader |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/radiant-crusader__BN3D-001913.jpg | https://blacknet3d.com/api/library/download/001913 (login) |
| BN3D-001912 | Pumpanda |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pumpanda__BN3D-001912.jpg | https://blacknet3d.com/api/library/download/001912 (login) |
| BN3D-001910 | Lámpara de mesa Prismheart |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-prismheart__BN3D-001910.jpg | https://blacknet3d.com/api/library/download/001910 (login) |
| BN3D-001909 | Press the Puppy |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/press-the-puppy__BN3D-001909.jpg | https://blacknet3d.com/api/library/download/001909 (login) |
| BN3D-001908 | Press the Cardinal |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/press-the-cardinal__BN3D-001908.jpg | https://blacknet3d.com/api/library/download/001908 (login) |
| BN3D-001907 | Marco magnético para foto tipo postal |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/marco-magnetico-para-foto-tipo-postal__BN3D-001907.jpg | https://blacknet3d.com/api/library/download/001907 (login) |
| BN3D-001906 | Pop Future Contenedor y Photocard |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pop-future-contenedor-y-photocard__BN3D-001906.jpg | https://blacknet3d.com/api/library/download/001906 (login) |
| BN3D-001905 | Polyframes compatible con IA |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/polyframes-compatible-con-ia__BN3D-001905.jpg | https://blacknet3d.com/api/library/download/001905 (login) |
| BN3D-001904 | Huevo juguetón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/huevo-jugueton__BN3D-001904.jpg | https://blacknet3d.com/api/library/download/001904 (login) |
| BN3D-001903 | Marco magnético para fotos Pixel Snap |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/marco-magnetico-para-fotos-pixel-snap__BN3D-001903.jpg | https://blacknet3d.com/api/library/download/001903 (login) |
| BN3D-001901 | Lámpara de mesa Deadly Sip |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-deadly-sip__BN3D-001901.jpg | https://blacknet3d.com/api/library/download/001901 (login) |
| BN3D-001900 | Crafted Weave Kit |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/crafted-weave-kit__BN3D-001900.jpg | https://blacknet3d.com/api/library/download/001900 (login) |
| BN3D-001899 | Coven Lord |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/coven-lord__BN3D-001899.jpg | https://blacknet3d.com/api/library/download/001899 (login) |
| BN3D-001898 | Kit de cuero clásico |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kit-de-cuero-clasico__BN3D-001898.jpg | https://blacknet3d.com/api/library/download/001898 (login) |
| BN3D-001897 | Bone Wing |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bone-wing__BN3D-001897.jpg | https://blacknet3d.com/api/library/download/001897 (login) |
| BN3D-001896 | Belly of the Beast |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/belly-of-the-beast__BN3D-001896.jpg | https://blacknet3d.com/api/library/download/001896 (login) |
| BN3D-001895 | Anty Tireless |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/anty-tireless__BN3D-001895.jpg | https://blacknet3d.com/api/library/download/001895 (login) |
| BN3D-001894 | Anty Static |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/anty-static__BN3D-001894.jpg | https://blacknet3d.com/api/library/download/001894 (login) |
| BN3D-001893 | Anty Smokey |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/anty-smokey__BN3D-001893.jpg | https://blacknet3d.com/api/library/download/001893 (login) |
| BN3D-001892 | Anty On Call |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/anty-on-call__BN3D-001892.jpg | https://blacknet3d.com/api/library/download/001892 (login) |
| BN3D-001891 | Anty Fully Boxed |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/anty-fully-boxed__BN3D-001891.jpg | https://blacknet3d.com/api/library/download/001891 (login) |
| BN3D-001890 | Mamut |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mamut__BN3D-001890.jpg | https://blacknet3d.com/api/library/download/001890 (login) |
| BN3D-001889 | Sistema reproductor masculino |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sistema-reproductor-masculino__BN3D-001889.jpg | https://blacknet3d.com/api/library/download/001889 (login) |
| BN3D-001886 | Merlin el pez espada |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/merlin-el-pez-espada__BN3D-001886.jpg | https://blacknet3d.com/api/library/download/001886 (login) |
| BN3D-001885 | Muñeco de nieve derritiéndose |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/muneco-de-nieve-derritiendose__BN3D-001885.jpg | https://blacknet3d.com/api/library/download/001885 (login) |
| BN3D-001884 | Mayura el pavo real |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mayura-el-pavo-real__BN3D-001884.jpg | https://blacknet3d.com/api/library/download/001884 (login) |
| BN3D-001883 | Master of Arrows |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/master-of-arrows__BN3D-001883.jpg | https://blacknet3d.com/api/library/download/001883 (login) |
| BN3D-001882 | Cubo marciano |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cubo-marciano__BN3D-001882.jpg | https://blacknet3d.com/api/library/download/001882 (login) |
| BN3D-001881 | Perchero mariachi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/perchero-mariachi__BN3D-001881.jpg | https://blacknet3d.com/api/library/download/001881 (login) |
| BN3D-001880 | Llavero de mamut |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-de-mamut__BN3D-001880.jpg | https://blacknet3d.com/api/library/download/001880 (login) |
| BN3D-001879 | Enrollador de cinta métrica Yarning for More |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/enrollador-de-cinta-metrica-yarning-for-more__BN3D-001879.jpg | https://blacknet3d.com/api/library/download/001879 (login) |
| BN3D-001877 | Bulldog francés |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bulldog-frances__BN3D-001877.jpg | https://blacknet3d.com/api/library/download/001877 (login) |
| BN3D-001876 | Frank, el Pug |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/frank-el-pug__BN3D-001876.jpg | https://blacknet3d.com/api/library/download/001876 (login) |
| BN3D-001875 | Frank |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/frank__BN3D-001875.jpg | https://blacknet3d.com/api/library/download/001875 (login) |
| BN3D-001872 | Flappy Chicken |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flappy-chicken__BN3D-001872.jpg | https://blacknet3d.com/api/library/download/001872 (login) |
| BN3D-001869 | Taza de café cayendo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/taza-de-cafe-cayendo__BN3D-001869.jpg | https://blacknet3d.com/api/library/download/001869 (login) |
| BN3D-001868 | Emojibot |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/emojibot__BN3D-001868.jpg | https://blacknet3d.com/api/library/download/001868 (login) |
| BN3D-001866 | Maíz comido |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/maiz-comido__BN3D-001866.jpg | https://blacknet3d.com/api/library/download/001866 (login) |
| BN3D-001865 | Cuenta regresiva de Pascua |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cuenta-regresiva-de-pascua__BN3D-001865.jpg | https://blacknet3d.com/api/library/download/001865 (login) |
| BN3D-001862 | Águila sobre las nubes |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/aguila-sobre-las-nubes__BN3D-001862.jpg | https://blacknet3d.com/api/library/download/001862 (login) |
| BN3D-001861 | Perchero de águila |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/perchero-de-aguila__BN3D-001861.jpg | https://blacknet3d.com/api/library/download/001861 (login) |
| BN3D-001860 | Taza de chocolate caliente con clicador |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/taza-de-chocolate-caliente-con-clicador__BN3D-001860.jpg | https://blacknet3d.com/api/library/download/001860 (login) |
| BN3D-001852 | Lámpara de mesa Don’t blink |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-dont-blink__BN3D-001852.jpg | https://blacknet3d.com/api/library/download/001852 (login) |
| BN3D-001851 | Dock n Roll soporte para dock |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dock-n-roll-soporte-para-dock__BN3D-001851.jpg | https://blacknet3d.com/api/library/download/001851 (login) |
| BN3D-001849 | Wicked Elvis Presley |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/wicked-elvis-presley__BN3D-001849.jpg | https://blacknet3d.com/api/library/download/001849 (login) |
| BN3D-001847 | Dispensador de agua automático para perros y otras mascotas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dispensador-de-agua-automatico-para-perros-y-otras-mascotas__BN3D-001847.jpg | https://blacknet3d.com/api/library/download/001847 (login) |
| BN3D-001841 | Dispensador de caramelos V2 (compatible universalmente) |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dispensador-de-caramelos-v2-compatible-universalmente__BN3D-001841.jpg | https://blacknet3d.com/api/library/download/001841 (login) |
| BN3D-001839 | Gaveteiro Loracê |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gaveteiro-lorace__BN3D-001839.jpg | https://blacknet3d.com/api/library/download/001839 (login) |
| BN3D-001838 | Cabeza de ciervo para vertedor de botella |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cabeza-de-ciervo-para-vertedor-de-botella__BN3D-001838.jpg | https://blacknet3d.com/api/library/download/001838 (login) |
| BN3D-001837 | Smashing Fulffy-Jarv |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/smashing-fulffy-jarv__BN3D-001837.jpg | https://blacknet3d.com/api/library/download/001837 (login) |
| BN3D-001834 | Tom Cat Peaky Blinders – Fan art urbano |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tom-cat-peaky-blinders-fan-art-urbano__BN3D-001834.jpg | https://blacknet3d.com/api/library/download/001834 (login) |
| BN3D-001833 | Jerry Peaky Blinders – Fan Art de estilo urbano |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jerry-peaky-blinders-fan-art-de-estilo-urbano__BN3D-001833.jpg | https://blacknet3d.com/api/library/download/001833 (login) |
| BN3D-001828 | 1970 Challenger RT |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/1970-challenger-rt__BN3D-001828.jpg | https://blacknet3d.com/api/library/download/001828 (login) |
| BN3D-001826 | Cangrejo articulado Mi pequeño amigo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cangrejo-articulado-mi-pequeno-amigo__BN3D-001826.jpg | https://blacknet3d.com/api/library/download/001826 (login) |
| BN3D-001824 | Almeja gigante fidget clicker y llavero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/almeja-gigante-fidget-clicker-y-llavero__BN3D-001824.jpg | https://blacknet3d.com/api/library/download/001824 (login) |
| BN3D-001821 | Liu Kang |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/liu-kang__BN3D-001821.jpg | https://blacknet3d.com/api/library/download/001821 (login) |
| BN3D-001819 | I Dream Of Jeannie |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/i-dream-of-jeannie__BN3D-001819.jpg | https://blacknet3d.com/api/library/download/001819 (login) |
| BN3D-001818 | Dementor |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dementor__BN3D-001818.jpg | https://blacknet3d.com/api/library/download/001818 (login) |
| BN3D-001817 | Zezuko 19 cm |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/zezuko-19-cm__BN3D-001817.jpg | https://blacknet3d.com/api/library/download/001817 (login) |
| BN3D-001816 | Soporte para mano de Wolverine |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-mano-de-wolverine__BN3D-001816.jpg | https://blacknet3d.com/api/library/download/001816 (login) |
| BN3D-001814 | Bulk Urban |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bulk-urban__BN3D-001814.jpg | https://blacknet3d.com/api/library/download/001814 (login) |
| BN3D-001811 | Juguete articulado Flexi Critter |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/juguete-articulado-flexi-critter__BN3D-001811.jpg | https://blacknet3d.com/api/library/download/001811 (login) |
| BN3D-001810 | Llavero articulado de ballena esqueleto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-articulado-de-ballena-esqueleto__BN3D-001810.jpg | https://blacknet3d.com/api/library/download/001810 (login) |
| BN3D-001808 | Sakamoto Days — Taro Sakamoto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sakamoto-days-taro-sakamoto__BN3D-001808.jpg | https://blacknet3d.com/api/library/download/001808 (login) |
| BN3D-001805 | Anatomía completa de hombre y mujer |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/anatomia-completa-de-hombre-y-mujer__BN3D-001805.jpg | https://blacknet3d.com/api/library/download/001805 (login) |
| BN3D-001804 | Férula de rodilla V3 y V4 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ferula-de-rodilla-v3-y-v4__BN3D-001804.jpg | https://blacknet3d.com/api/library/download/001804 (login) |
| BN3D-001803 | Rigidizador de cuello |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rigidizador-de-cuello__BN3D-001803.jpg | https://blacknet3d.com/api/library/download/001803 (login) |
| BN3D-001802 | Ojo humano |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ojo-humano__BN3D-001802.jpg | https://blacknet3d.com/api/library/download/001802 (login) |
| BN3D-001801 | Cerebro humano |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cerebro-humano__BN3D-001801.jpg | https://blacknet3d.com/api/library/download/001801 (login) |
| BN3D-001800 | Cráneo humano adulto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/craneo-humano-adulto__BN3D-001800.jpg | https://blacknet3d.com/api/library/download/001800 (login) |
| BN3D-001799 | Modelo anatómico |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/modelo-anatomico__BN3D-001799.jpg | https://blacknet3d.com/api/library/download/001799 (login) |
| BN3D-001798 | Modelo de pelvis femenina magnética de 6 piezas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/modelo-de-pelvis-femenina-magnetica-de-6-piezas__BN3D-001798.jpg | https://blacknet3d.com/api/library/download/001798 (login) |
| BN3D-001797 | Soporte para modelo médico de corazón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-modelo-medico-de-corazon__BN3D-001797.jpg | https://blacknet3d.com/api/library/download/001797 (login) |
| BN3D-001796 | Férula para muñeca |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ferula-para-muneca__BN3D-001796.jpg | https://blacknet3d.com/api/library/download/001796 (login) |
| BN3D-001795 | Huesos de la mano humana: pulgar |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/huesos-de-la-mano-humana-pulgar__BN3D-001795.jpg | https://blacknet3d.com/api/library/download/001795 (login) |
| BN3D-001794 | Freddy Mercury — I Want to Break Free |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/freddy-mercury-i-want-to-break-free__BN3D-001794.jpg | https://blacknet3d.com/api/library/download/001794 (login) |
| BN3D-001793 | Raditz de la Torre Negra para coleccionistas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/raditz-de-la-torre-negra-para-coleccionistas__BN3D-001793.jpg | https://blacknet3d.com/api/library/download/001793 (login) |
| BN3D-001787 | Diorama de Men in Black |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/diorama-de-men-in-black__BN3D-001787.jpg | https://blacknet3d.com/api/library/download/001787 (login) |
| BN3D-001786 | Casco NinjaGo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-ninjago__BN3D-001786.jpg | https://blacknet3d.com/api/library/download/001786 (login) |
| BN3D-001785 | Boxi3D Lilypad Cubo de pochoclos |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/boxi3d-lilypad-cubo-de-pochoclos__BN3D-001785.jpg | https://blacknet3d.com/api/library/download/001785 (login) |
| BN3D-001784 | Figurita Woody |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/figurita-woody__BN3D-001784.jpg | https://blacknet3d.com/api/library/download/001784 (login) |
| BN3D-001780 | Timmy, Shaun el cordero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/timmy-shaun-el-cordero__BN3D-001780.jpg | https://blacknet3d.com/api/library/download/001780 (login) |
| BN3D-001777 | Anime Girls Sakura |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/anime-girls-sakura__BN3D-001777.jpg | https://blacknet3d.com/api/library/download/001777 (login) |
| BN3D-001776 | Casco de Shrek |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-de-shrek__BN3D-001776.jpg | https://blacknet3d.com/api/library/download/001776 (login) |
| BN3D-001775 | Busto retrato de Bruce Lee |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/busto-retrato-de-bruce-lee__BN3D-001775.jpg | https://blacknet3d.com/api/library/download/001775 (login) |
| BN3D-001774 | Chuck Norris escultura |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chuck-norris-escultura__BN3D-001774.jpg | https://blacknet3d.com/api/library/download/001774 (login) |
| BN3D-001773 | Bruce Lee Escultura |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bruce-lee-escultura__BN3D-001773.jpg | https://blacknet3d.com/api/library/download/001773 (login) |
| BN3D-001772 | Diorama The Way of the Dragon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/diorama-the-way-of-the-dragon__BN3D-001772.jpg | https://blacknet3d.com/api/library/download/001772 (login) |
| BN3D-001767 | Sylvester y Tweety |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sylvester-y-tweety__BN3D-001767.jpg | https://blacknet3d.com/api/library/download/001767 (login) |
| BN3D-001766 | Kayot |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kayot__BN3D-001766.jpg | https://blacknet3d.com/api/library/download/001766 (login) |
| BN3D-001761 | Soporte para teléfono Pixel |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-telefono-pixel__BN3D-001761.jpg | https://blacknet3d.com/api/library/download/001761 (login) |
| BN3D-001760 | Soporte para control de cabeza de dragón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-control-de-cabeza-de-dragon__BN3D-001760.jpg | https://blacknet3d.com/api/library/download/001760 (login) |
| BN3D-001755 | Super saiyaman |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/super-saiyaman__BN3D-001755-1.jpg | https://blacknet3d.com/api/library/download/001755 (login) |
| BN3D-001754 | Popeye H2D |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/popeye-h2d__BN3D-001754.jpg | https://blacknet3d.com/api/library/download/001754 (login) |
| BN3D-001752 | Cascos Psycho Ranger |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cascos-psycho-ranger__BN3D-001752.jpg | https://blacknet3d.com/api/library/download/001752 (login) |
| BN3D-001751 | Cyberpop Kung Lao multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/cyberpop-kung-lao-multiparts__BN3D-001751.jpg | https://blacknet3d.com/api/library/download/001751 (login) |
| BN3D-001749 | Toy Story Juice Box |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/toy-story-juice-box__BN3D-001749.jpg | https://blacknet3d.com/api/library/download/001749 (login) |
| BN3D-001745 | Soporte universal para control inspirado en Deadpool |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-universal-para-control-inspirado-en-deadpool__BN3D-001745.jpg | https://blacknet3d.com/api/library/download/001745 (login) |
| BN3D-001744 | Mini Eisenberg |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mini-eisenberg__BN3D-001744.jpg | https://blacknet3d.com/api/library/download/001744 (login) |
| BN3D-001736 | Shadow Moon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/shadow-moon__BN3D-001736.jpg | https://blacknet3d.com/api/library/download/001736 (login) |
| BN3D-001731 | Minion urban vibe |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/minion-urban-vibe__BN3D-001731.jpg | https://blacknet3d.com/api/library/download/001731 (login) |
| BN3D-001730 | Pinky Urban Style |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pinky-urban-style__BN3D-001730.jpg | https://blacknet3d.com/api/library/download/001730 (login) |
| BN3D-001729 | Pez payaso tejido a escala 100% |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pez-payaso-tejido-a-escala-100__BN3D-001729.jpg | https://blacknet3d.com/api/library/download/001729 (login) |
| BN3D-001728 | Love Box (AMS) |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/love-box-ams__BN3D-001728.jpg | https://blacknet3d.com/api/library/download/001728 (login) |
| BN3D-001724 | Minion de invierno |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/minion-de-invierno__BN3D-001724.jpg | https://blacknet3d.com/api/library/download/001724 (login) |
| BN3D-001722 | Masha 2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/masha-2__BN3D-001722.jpg | https://blacknet3d.com/api/library/download/001722 (login) |
| BN3D-001721 | Art the Clown fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/art-the-clown-fan-art-no-ams-multiparts__BN3D-001721.jpg | https://blacknet3d.com/api/library/download/001721 (login) |
| BN3D-001719 | Martillo de Thor Smash |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/martillo-de-thor-smash__BN3D-001719.jpg | https://blacknet3d.com/api/library/download/001719 (login) |
| BN3D-001715 | Maracaná |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/maracana__BN3D-001715.jpg | https://blacknet3d.com/api/library/download/001715 (login) |
| BN3D-001714 | Estádio Rei Pelé (multicolor) | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/estadio-rei-pele-multicolor__BN3D-001714.jpg | https://blacknet3d.com/api/library/download/001714 (login) |
| BN3D-001713 | Trofeo MVP |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/trofeo-mvp__BN3D-001713.jpg | https://blacknet3d.com/api/library/download/001713 (login) |
| BN3D-001711 | Estadio Beira Rio |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/estadio-beira-rio__BN3D-001711.jpg | https://blacknet3d.com/api/library/download/001711 (login) |
| BN3D-001710 | Estadio do Dragão Porto multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/estadio-do-dragao-porto-multicolor__BN3D-001710.jpg | https://blacknet3d.com/api/library/download/001710 (login) |
| BN3D-001709 | Sao Januario multiparts completo | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/sao-januario-multiparts-completo__BN3D-001709.jpg | https://blacknet3d.com/api/library/download/001709 (login) |
| BN3D-001708 | Arena MRV completa multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/arena-mrv-completa-multicolor__BN3D-001708.jpg | https://blacknet3d.com/api/library/download/001708 (login) |
| BN3D-001707 | Gremio |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gremio__BN3D-001707.jpg | https://blacknet3d.com/api/library/download/001707 (login) |
| BN3D-001706 | Messi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/messi__BN3D-001706.jpg | https://blacknet3d.com/api/library/download/001706 (login) |
| BN3D-001704 | Protector de figuritas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/protector-de-figuritas__BN3D-001704.jpg | https://blacknet3d.com/api/library/download/001704 (login) |
| BN3D-001703 | Llaveros de equipos de Primera División |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llaveros-de-equipos-de-primera-division__BN3D-001703.jpg | https://blacknet3d.com/api/library/download/001703 (login) |
| BN3D-001702 | Caja doble Vini |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caja-doble-vini__BN3D-001702.jpg | https://blacknet3d.com/api/library/download/001702 (login) |
| BN3D-001700 | Copa del mundo cortada para Bambu Lab A1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/copa-del-mundo-cortada-para-bambu-lab-a1__BN3D-001700.jpg | https://blacknet3d.com/api/library/download/001700 (login) |
| BN3D-001699 | Leo Messi beso Mundial |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/leo-messi-beso-mundial__BN3D-001699.jpg | https://blacknet3d.com/api/library/download/001699 (login) |
| BN3D-001698 | Messi figura |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/messi-figura__BN3D-001698.jpg | https://blacknet3d.com/api/library/download/001698 (login) |
| BN3D-001696 | Colección de cajas de figuritas, Copa del Mundo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/coleccion-de-cajas-de-figuritas-copa-del-mundo__BN3D-001696.jpg | https://blacknet3d.com/api/library/download/001696 (login) |
| BN3D-001694 | Juego de sellos de arcilla mini de 10 mm de alta definición, sin necesidad de boquilla |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/juego-de-sellos-de-arcilla-mini-de-10-mm-de-alta-definicion-sin-necesidad-de-boquilla__BN3D-001694.jpg | https://blacknet3d.com/api/library/download/001694 (login) |
| BN3D-001693 | Albert Einstein — modelo adorable AMS |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/albert-einstein-modelo-adorable-ams__BN3D-001693.jpg | https://blacknet3d.com/api/library/download/001693 (login) |
| BN3D-001688 | Figurina de Woody |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/figurina-de-woody__BN3D-001688.jpg | https://blacknet3d.com/api/library/download/001688 (login) |
| BN3D-001687 | Skeletons Hip Hop |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/skeletons-hip-hop__BN3D-001687.jpg | https://blacknet3d.com/api/library/download/001687 (login) |
| BN3D-001685 | Messi 10 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/messi-10__BN3D-001685-1.jpg | https://blacknet3d.com/api/library/download/001685 (login) |
| BN3D-001683 | Llavero de coyote |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-de-coyote__BN3D-001683.jpg | https://blacknet3d.com/api/library/download/001683 (login) |
| BN3D-001682 | Minion Artur Shelby |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/minion-artur-shelby__BN3D-001682.jpg | https://blacknet3d.com/api/library/download/001682 (login) |
| BN3D-001681 | Hunk Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/hunk-chibi__BN3D-001681.jpg | https://blacknet3d.com/api/library/download/001681 (login) |
| BN3D-001680 | Varita de Super Sailor Moon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/varita-de-super-sailor-moon__BN3D-001680.jpg | https://blacknet3d.com/api/library/download/001680 (login) |
| BN3D-001678 | Collar de Magneto 97 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/collar-de-magneto-97__BN3D-001678.jpg | https://blacknet3d.com/api/library/download/001678 (login) |
| BN3D-001676 | Pangolín Clicker Fidget |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pangolin-clicker-fidget__BN3D-001676.jpg | https://blacknet3d.com/api/library/download/001676 (login) |
| BN3D-001675 | Alien Clickers |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/alien-clickers__BN3D-001675.jpg | https://blacknet3d.com/api/library/download/001675 (login) |
| BN3D-001674 | Samurái Flexi Factory |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/samurai-flexi-factory__BN3D-001674.jpg | https://blacknet3d.com/api/library/download/001674 (login) |
| BN3D-001673 | Tweety Urban |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tweety-urban__BN3D-001673.jpg | https://blacknet3d.com/api/library/download/001673 (login) |
| BN3D-001669 | Ángel sentado multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/angel-sentado-multipartes__BN3D-001669.jpg | https://blacknet3d.com/api/library/download/001669 (login) |
| BN3D-001666 | Soporte para control de God of War |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-control-de-god-of-war__BN3D-001666.jpg | https://blacknet3d.com/api/library/download/001666 (login) |
| BN3D-001664 | soporte para dos controles |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-dos-controles__BN3D-001664.jpg | https://blacknet3d.com/api/library/download/001664 (login) |
| BN3D-001660 | Vegito |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vegito__BN3D-001660.jpg | https://blacknet3d.com/api/library/download/001660 (login) |
| BN3D-001657 | Gogeta |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gogeta__BN3D-001657.jpg | https://blacknet3d.com/api/library/download/001657 (login) |
| BN3D-001656 | Taz estilo urbano edición vibes street style icono No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/taz-estilo-urbano-edicion-vibes-street-style-icono-no-ams__BN3D-001656.jpg | https://blacknet3d.com/api/library/download/001656 (login) |
| BN3D-001654 | The Hare CW Prestige |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/the-hare-cw-prestige__BN3D-001654.jpg | https://blacknet3d.com/api/library/download/001654 (login) |
| BN3D-001653 | Máquina expendedora RetroBites |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/maquina-expendedora-retrobites__BN3D-001653.jpg | https://blacknet3d.com/api/library/download/001653 (login) |
| BN3D-001652 | Pack de llaveros anime chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pack-de-llaveros-anime-chibi__BN3D-001652.jpg | https://blacknet3d.com/api/library/download/001652 (login) |
| BN3D-001650 | Sub-Zero de Mortal Kombat |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sub-zero-de-mortal-kombat__BN3D-001650.jpg | https://blacknet3d.com/api/library/download/001650 (login) |
| BN3D-001649 | Scorpion de Mortal Kombat |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/scorpion-de-mortal-kombat__BN3D-001649.jpg | https://blacknet3d.com/api/library/download/001649 (login) |
| BN3D-001642 | Bee Figures Alpha 5 Power Rangers |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bee-figures-alpha-5-power-rangers__BN3D-001642.jpg | https://blacknet3d.com/api/library/download/001642 (login) |
| BN3D-001641 | Princesa Leia |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/princesa-leia__BN3D-001641.jpg | https://blacknet3d.com/api/library/download/001641 (login) |
| BN3D-001640 | Lagartha 1-6 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lagartha-1-6__BN3D-001640.jpg | https://blacknet3d.com/api/library/download/001640 (login) |
| BN3D-001639 | Princesa Peach estilo Peaky Blinders |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/princesa-peach-estilo-peaky-blinders__BN3D-001639.jpg | https://blacknet3d.com/api/library/download/001639 (login) |
| BN3D-001638 | Bob James Bob Minion 007 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bob-james-bob-minion-007__BN3D-001638.jpg | https://blacknet3d.com/api/library/download/001638 (login) |
| BN3D-001635 | Alohomora |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/alohomora__BN3D-001635.jpg | https://blacknet3d.com/api/library/download/001635 (login) |
| BN3D-001634 | Little Big Head Voldemort |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/little-big-head-voldemort__BN3D-001634.jpg | https://blacknet3d.com/api/library/download/001634 (login) |
| BN3D-001629 | Bellatrix |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bellatrix__BN3D-001629.jpg | https://blacknet3d.com/api/library/download/001629 (login) |
| BN3D-001618 | Wicked — Castillo de Hogwarts |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/wicked-castillo-de-hogwarts__BN3D-001618.jpg | https://blacknet3d.com/api/library/download/001618 (login) |
| BN3D-001616 | Estatua de Voldemort |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/estatua-de-voldemort__BN3D-001616.jpg | https://blacknet3d.com/api/library/download/001616 (login) |
| BN3D-001614 | Mate imperial HP |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mate-imperial-hp__BN3D-001614.jpg | https://blacknet3d.com/api/library/download/001614 (login) |
| BN3D-001613 | Vaso Harry |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vaso-harry__BN3D-001613.jpg | https://blacknet3d.com/api/library/download/001613 (login) |
| BN3D-001611 | El Sombrero Seleccionador |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/el-sombrero-seleccionador__BN3D-001611.jpg | https://blacknet3d.com/api/library/download/001611 (login) |
| BN3D-001609 | Mega Man |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mega-man__BN3D-001609.jpg | https://blacknet3d.com/api/library/download/001609 (login) |
| BN3D-001608 | Vecna |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vecna__BN3D-001608.jpg | https://blacknet3d.com/api/library/download/001608 (login) |
| BN3D-001607 | Demodog |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/demodog__BN3D-001607.jpg | https://blacknet3d.com/api/library/download/001607 (login) |
| BN3D-001604 | lagarto con vidrio roto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lagarto-con-vidrio-roto__BN3D-001604.jpg | https://blacknet3d.com/api/library/download/001604 (login) |
| BN3D-001603 | No Face |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/no-face__BN3D-001603.jpg | https://blacknet3d.com/api/library/download/001603 (login) |
| BN3D-001602 | Mini Wonka |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mini-wonka__BN3D-001602.jpg | https://blacknet3d.com/api/library/download/001602 (login) |
| BN3D-001601 | Mini Michael Myers |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mini-michael-myers__BN3D-001601.jpg | https://blacknet3d.com/api/library/download/001601 (login) |
| BN3D-001600 | Mini Jawa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mini-jawa__BN3D-001600.jpg | https://blacknet3d.com/api/library/download/001600 (login) |
| BN3D-001599 | Mini Edward Scissorhands |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mini-edward-scissorhands__BN3D-001599.jpg | https://blacknet3d.com/api/library/download/001599 (login) |
| BN3D-001595 | Cubone |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cubone__BN3D-001595.jpg | https://blacknet3d.com/api/library/download/001595 (login) |
| BN3D-001594 | Godzilla |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/godzilla__BN3D-001594.jpg | https://blacknet3d.com/api/library/download/001594 (login) |
| BN3D-001589 | Art the Clown |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/art-the-clown__BN3D-001589.jpg | https://blacknet3d.com/api/library/download/001589 (login) |
| BN3D-001588 | Demogorgon llavero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/demogorgon-llavero__BN3D-001588.jpg | https://blacknet3d.com/api/library/download/001588 (login) |
| BN3D-001586 | Zoey |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/zoey__BN3D-001586.jpg | https://blacknet3d.com/api/library/download/001586 (login) |
| BN3D-001585 | Rumi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rumi__BN3D-001585.jpg | https://blacknet3d.com/api/library/download/001585 (login) |
| BN3D-001583 | Little Pennywise |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/little-pennywise__BN3D-001583.jpg | https://blacknet3d.com/api/library/download/001583 (login) |
| BN3D-001581 | Little Zero el perro fantasma |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/little-zero-el-perro-fantasma__BN3D-001581.jpg | https://blacknet3d.com/api/library/download/001581 (login) |
| BN3D-001580 | Xenomorph |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/xenomorph__BN3D-001580.jpg | https://blacknet3d.com/api/library/download/001580 (login) |
| BN3D-001578 | Kursed One FreddyPhone Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kursed-one-freddyphone-flexi__BN3D-001578.jpg | https://blacknet3d.com/api/library/download/001578 (login) |
| BN3D-001577 | Boxi3D Shorty (Killer Klown) |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/boxi3d-shorty-killer-klown__BN3D-001577.jpg | https://blacknet3d.com/api/library/download/001577 (login) |
| BN3D-001575 | Capybara |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/capybara__BN3D-001575.jpg | https://blacknet3d.com/api/library/download/001575 (login) |
| BN3D-001573 | Light Fury |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/light-fury__BN3D-001573.jpg | https://blacknet3d.com/api/library/download/001573 (login) |
| BN3D-001572 | Little Oogie Boogie |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/little-oogie-boogie__BN3D-001572.jpg | https://blacknet3d.com/api/library/download/001572 (login) |
| BN3D-001571 | Predator |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/predator__BN3D-001571.jpg | https://blacknet3d.com/api/library/download/001571 (login) |
| BN3D-001570 | Michael Myers |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/michael-myers__BN3D-001570.jpg | https://blacknet3d.com/api/library/download/001570 (login) |
| BN3D-001569 | Jack Skellington |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jack-skellington__BN3D-001569.jpg | https://blacknet3d.com/api/library/download/001569 (login) |
| BN3D-001568 | Corazón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/corazon__BN3D-001568.jpg | https://blacknet3d.com/api/library/download/001568 (login) |
| BN3D-001567 | Toothless (Night Fury) |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/toothless-night-fury__BN3D-001567.jpg | https://blacknet3d.com/api/library/download/001567 (login) |
| BN3D-001566 | Coraline |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/coraline__BN3D-001566.jpg | https://blacknet3d.com/api/library/download/001566 (login) |
| BN3D-001564 | Golden Retriever |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/golden-retriever__BN3D-001564.jpg | https://blacknet3d.com/api/library/download/001564 (login) |
| BN3D-001563 | Cookie Gecko |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cookie-gecko__BN3D-001563.jpg | https://blacknet3d.com/api/library/download/001563 (login) |
| BN3D-001562 | Unicornio esqueleto pequeño |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/unicornio-esqueleto-pequeno__BN3D-001562.jpg | https://blacknet3d.com/api/library/download/001562 (login) |
| BN3D-001561 | Grinch |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/grinch__BN3D-001561.jpg | https://blacknet3d.com/api/library/download/001561 (login) |
| BN3D-001560 | Búho nevado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/buho-nevado__BN3D-001560.jpg | https://blacknet3d.com/api/library/download/001560 (login) |
| BN3D-001549 | Eminem |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/eminem__BN3D-001549.jpg | https://blacknet3d.com/api/library/download/001549 (login) |
| BN3D-001548 | Piranha Plant S — Versión de puntos SP PLA — Tornillos autorroscantes |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/piranha-plant-s-version-de-puntos-sp-pla-tornillos-autorroscantes__BN3D-001548.jpg | https://blacknet3d.com/api/library/download/001548 (login) |
| BN3D-001547 | Chester Cheetah Cheetos |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chester-cheetah-cheetos__BN3D-001547.jpg | https://blacknet3d.com/api/library/download/001547 (login) |
| BN3D-001542 | Boxy Boo de Poppy Playtime |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/boxy-boo-de-poppy-playtime__BN3D-001542.jpg | https://blacknet3d.com/api/library/download/001542 (login) |
| BN3D-001540 | Poppy Playtime — Kissi Missi Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/poppy-playtime-kissi-missi-flexi__BN3D-001540.jpg | https://blacknet3d.com/api/library/download/001540 (login) |
| BN3D-001539 | Huggy Wuggy Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/huggy-wuggy-flexi__BN3D-001539.jpg | https://blacknet3d.com/api/library/download/001539 (login) |
| BN3D-001538 | Agarrini La Palini |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/agarrini-la-palini__BN3D-001538.jpg | https://blacknet3d.com/api/library/download/001538 (login) |
| BN3D-001537 | Bananita Dolfinita |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bananita-dolfinita__BN3D-001537.jpg | https://blacknet3d.com/api/library/download/001537 (login) |
| BN3D-001536 | Orcalero Orcala multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/orcalero-orcala-multicolor__BN3D-001536.jpg | https://blacknet3d.com/api/library/download/001536 (login) |
| BN3D-001535 | Tripi Tropi Tropa Tripa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tripi-tropi-tropa-tripa__BN3D-001535.jpg | https://blacknet3d.com/api/library/download/001535 (login) |
| BN3D-001533 | Catnap flexi articulado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/catnap-flexi-articulado__BN3D-001533.jpg | https://blacknet3d.com/api/library/download/001533 (login) |
| BN3D-001532 | Ballerino Lololo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ballerino-lololo__BN3D-001532.jpg | https://blacknet3d.com/api/library/download/001532 (login) |
| BN3D-001530 | Tripa Tropa Tralala Lirilira Tung Tung Sahur Boneca Tralalero Tripi Tropa Crocodina |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tripa-tropa-tralala-lirilira-tung-tung-sahur-boneca-tralalero-tripi-tropa-crocodina__BN3D-001530.jpg | https://blacknet3d.com/api/library/download/001530 (login) |
| BN3D-001529 | STREWBERRY ELEPHAN Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/strewberry-elephan-flexi__BN3D-001529.jpg | https://blacknet3d.com/api/library/download/001529 (login) |
| BN3D-001528 | ZOEY Kpop |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/zoey-kpop__BN3D-001528.jpg | https://blacknet3d.com/api/library/download/001528 (login) |
| BN3D-001527 | RUMI Kpop |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rumi-kpop__BN3D-001527.jpg | https://blacknet3d.com/api/library/download/001527 (login) |
| BN3D-001526 | Mira Kpop |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mira-kpop__BN3D-001526.jpg | https://blacknet3d.com/api/library/download/001526 (login) |
| BN3D-001524 | Búho 99 noches en el bosque |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/buho-99-noches-en-el-bosque__BN3D-001524.jpg | https://blacknet3d.com/api/library/download/001524 (login) |
| BN3D-001523 | Cuerpo 67 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cuerpo-67__BN3D-001523.jpg | https://blacknet3d.com/api/library/download/001523 (login) |
| BN3D-001521 | Tralalodon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tralalodon__BN3D-001521.jpg | https://blacknet3d.com/api/library/download/001521 (login) |
| BN3D-001520 | Cabra |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cabra__BN3D-001520.jpg | https://blacknet3d.com/api/library/download/001520 (login) |
| BN3D-001517 | Dandy Flexi de Dandy's World |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dandy-flexi-de-dandy-s-world__BN3D-001517.jpg | https://blacknet3d.com/api/library/download/001517 (login) |
| BN3D-001515 | Papyrus Flexi Multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/papyrus-flexi-multicolor__BN3D-001515.jpg | https://blacknet3d.com/api/library/download/001515 (login) |
| BN3D-001512 | ALF Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/alf-flexi__BN3D-001512.jpg | https://blacknet3d.com/api/library/download/001512 (login) |
| BN3D-001511 | Hyakutaro Ichimonji Flexi multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/hyakutaro-ichimonji-flexi-multicolor__BN3D-001511.jpg | https://blacknet3d.com/api/library/download/001511 (login) |
| BN3D-001510 | Cultista hacha — 99 noches en el bosque |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cultista-hacha-99-noches-en-el-bosque__BN3D-001510.jpg | https://blacknet3d.com/api/library/download/001510 (login) |
| BN3D-001509 | Vaso Snoopy multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/vaso-snoopy-multicolor__BN3D-001509.jpg | https://blacknet3d.com/api/library/download/001509 (login) |
| BN3D-001506 | Vaso cultista hacha |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vaso-cultista-hacha__BN3D-001506.jpg | https://blacknet3d.com/api/library/download/001506 (login) |
| BN3D-001505 | Freddy flexi multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/freddy-flexi-multicolor__BN3D-001505.jpg | https://blacknet3d.com/api/library/download/001505 (login) |
| BN3D-001504 | Bonnye Flexi Multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/bonnye-flexi-multicolor__BN3D-001504.jpg | https://blacknet3d.com/api/library/download/001504 (login) |
| BN3D-001503 | Foxi Flexi multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/foxi-flexi-multicolor__BN3D-001503.jpg | https://blacknet3d.com/api/library/download/001503 (login) |
| BN3D-001502 | Chica Cupcake Flexi Multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/chica-cupcake-flexi-multicolor__BN3D-001502.jpg | https://blacknet3d.com/api/library/download/001502 (login) |
| BN3D-001501 | ZAYU |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/zayu__BN3D-001501.jpg | https://blacknet3d.com/api/library/download/001501 (login) |
| BN3D-001499 | Noobini Pizzanini articulado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/noobini-pizzanini-articulado__BN3D-001499.jpg | https://blacknet3d.com/api/library/download/001499 (login) |
| BN3D-001498 | Bisonte Giuppitere Giuppercito multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/bisonte-giuppitere-giuppercito-multicolor__BN3D-001498.jpg | https://blacknet3d.com/api/library/download/001498 (login) |
| BN3D-001497 | Cristina Balcón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cristina-balcon__BN3D-001497.jpg | https://blacknet3d.com/api/library/download/001497 (login) |
| BN3D-001496 | Jinu Flexi Multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/jinu-flexi-multicolor__BN3D-001496.jpg | https://blacknet3d.com/api/library/download/001496 (login) |
| BN3D-001493 | Jarrini Ruidozini |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jarrini-ruidozini__BN3D-001493.jpg | https://blacknet3d.com/api/library/download/001493 (login) |
| BN3D-001492 | Maple Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/maple-flexi__BN3D-001492.jpg | https://blacknet3d.com/api/library/download/001492 (login) |
| BN3D-001491 | UDIN DIN DIN DUN |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/udin-din-din-dun__BN3D-001491.jpg | https://blacknet3d.com/api/library/download/001491 (login) |
| BN3D-001489 | La Karkerkur combinación |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/la-karkerkur-combinacion__BN3D-001489.jpg | https://blacknet3d.com/api/library/download/001489 (login) |
| BN3D-001488 | Bailarina Capuchina |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bailarina-capuchina__BN3D-001488.jpg | https://blacknet3d.com/api/library/download/001488 (login) |
| BN3D-001487 | Capuchino asesino |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/capuchino-asesino__BN3D-001487.jpg | https://blacknet3d.com/api/library/download/001487 (login) |
| BN3D-001486 | BRR BRR PATAPIM |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/brr-brr-patapim__BN3D-001486.jpg | https://blacknet3d.com/api/library/download/001486 (login) |
| BN3D-001485 | Karkir Kurkarkar Kur Kur |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/karkir-kurkarkar-kur-kur__BN3D-001485.jpg | https://blacknet3d.com/api/library/download/001485 (login) |
| BN3D-001484 | Bulbito Bandito Traktorito |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bulbito-bandito-traktorito__BN3D-001484.jpg | https://blacknet3d.com/api/library/download/001484 (login) |
| BN3D-001483 | PAR RAHMAT MAMAT |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/par-rahmat-mamat__BN3D-001483.jpg | https://blacknet3d.com/api/library/download/001483 (login) |
| BN3D-001482 | Tititi tititi tititi sahur |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tititi-tititi-tititi-sahur__BN3D-001482.jpg | https://blacknet3d.com/api/library/download/001482 (login) |
| BN3D-001480 | Vaso burro multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/vaso-burro-multicolor__BN3D-001480.jpg | https://blacknet3d.com/api/library/download/001480 (login) |
| BN3D-001479 | Vaso Tycoco |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vaso-tycoco__BN3D-001479.jpg | https://blacknet3d.com/api/library/download/001479 (login) |
| BN3D-001478 | Svinino Biombardino |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/svinino-biombardino__BN3D-001478.jpg | https://blacknet3d.com/api/library/download/001478 (login) |
| BN3D-001476 | Chip y Dale Peaky Blinders Urban Vibes Fan Art |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chip-y-dale-peaky-blinders-urban-vibes-fan-art__BN3D-001476.jpg | https://blacknet3d.com/api/library/download/001476 (login) |
| BN3D-001474 | Black Ranger |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/black-ranger__BN3D-001474.jpg | https://blacknet3d.com/api/library/download/001474 (login) |
| BN3D-001473 | Leonardo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/leonardo__BN3D-001473.jpg | https://blacknet3d.com/api/library/download/001473 (login) |
| BN3D-001472 | Batgirl |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/batgirl__BN3D-001472.jpg | https://blacknet3d.com/api/library/download/001472 (login) |
| BN3D-001470 | Pokédex |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pokedex__BN3D-001470.jpg | https://blacknet3d.com/api/library/download/001470 (login) |
| BN3D-001465 | Ditto de tamaño real |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ditto-de-tamano-real__BN3D-001465.jpg | https://blacknet3d.com/api/library/download/001465 (login) |
| BN3D-001461 | Cell Max |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cell-max__BN3D-001461.jpg | https://blacknet3d.com/api/library/download/001461 (login) |
| BN3D-001460 | Pepe Le Pew |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pepe-le-pew__BN3D-001460.jpg | https://blacknet3d.com/api/library/download/001460 (login) |
| BN3D-001457 | Soporte para control Psy Duck |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-control-psy-duck__BN3D-001457.jpg | https://blacknet3d.com/api/library/download/001457 (login) |
| BN3D-001456 | Soporte para control Meowth |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-control-meowth__BN3D-001456.jpg | https://blacknet3d.com/api/library/download/001456 (login) |
| BN3D-001452 | Lámpara de mesa espiral Helix estilo mid-century moderno |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-espiral-helix-estilo-mid-century-moderno__BN3D-001452.jpg | https://blacknet3d.com/api/library/download/001452 (login) |
| BN3D-001451 | Portallaves Gancho |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/portallaves-gancho__BN3D-001451.jpg | https://blacknet3d.com/api/library/download/001451 (login) |
| BN3D-001450 | Nueva araña grande 2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/nueva-arana-grande-2__BN3D-001450.jpg | https://blacknet3d.com/api/library/download/001450 (login) |
| BN3D-001448 | Copa do Mundo — Tijolo Quebrado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/copa-do-mundo-tijolo-quebrado__BN3D-001448.jpg | https://blacknet3d.com/api/library/download/001448 (login) |
| BN3D-001447 | Lámpara Twist de estilo arquitectónico para mesa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-twist-de-estilo-arquitectonico-para-mesa__BN3D-001447.jpg | https://blacknet3d.com/api/library/download/001447 (login) |
| BN3D-001446 | Backyardigans Set |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/backyardigans-set__BN3D-001446.jpg | https://blacknet3d.com/api/library/download/001446 (login) |
| BN3D-001444 | Switch Dock |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/switch-dock__BN3D-001444.jpg | https://blacknet3d.com/api/library/download/001444 (login) |
| BN3D-001443 | Soporte universal para control Predator |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-universal-para-control-predator__BN3D-001443.jpg | https://blacknet3d.com/api/library/download/001443 (login) |
| BN3D-001442 | Soporte para control de Haunter |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-control-de-haunter__BN3D-001442.jpg | https://blacknet3d.com/api/library/download/001442 (login) |
| BN3D-001441 | Daffy Duck |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/daffy-duck__BN3D-001441.jpg | https://blacknet3d.com/api/library/download/001441 (login) |
| BN3D-001432 | Bingo tamaño real |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bingo-tamano-real__BN3D-001432.jpg | https://blacknet3d.com/api/library/download/001432 (login) |
| BN3D-001430 | Chibi Skeletor |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chibi-skeletor__BN3D-001430.jpg | https://blacknet3d.com/api/library/download/001430 (login) |
| BN3D-001429 | Chibi Station — Mask of Death — Sant Seya |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chibi-station-mask-of-death-sant-seya__BN3D-001429.jpg | https://blacknet3d.com/api/library/download/001429 (login) |
| BN3D-001428 | Chibi Courage el perro cobarde |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chibi-courage-el-perro-cobarde__BN3D-001428.jpg | https://blacknet3d.com/api/library/download/001428 (login) |
| BN3D-001427 | Gogeta chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gogeta-chibi__BN3D-001427.jpg | https://blacknet3d.com/api/library/download/001427 (login) |
| BN3D-001425 | Chibi Station de Jason |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chibi-station-de-jason__BN3D-001425.jpg | https://blacknet3d.com/api/library/download/001425 (login) |
| BN3D-001424 | DC Raven Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dc-raven-chibi__BN3D-001424.jpg | https://blacknet3d.com/api/library/download/001424 (login) |
| BN3D-001421 | Darth Talon Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/darth-talon-chibi__BN3D-001421.jpg | https://blacknet3d.com/api/library/download/001421 (login) |
| BN3D-001418 | Peacemaker Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/peacemaker-chibi__BN3D-001418.jpg | https://blacknet3d.com/api/library/download/001418 (login) |
| BN3D-001417 | Zuko Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/zuko-chibi__BN3D-001417.jpg | https://blacknet3d.com/api/library/download/001417 (login) |
| BN3D-001416 | Metalhead Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/metalhead-chibi__BN3D-001416.jpg | https://blacknet3d.com/api/library/download/001416 (login) |
| BN3D-001412 | Coloso Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/coloso-chibi__BN3D-001412.jpg | https://blacknet3d.com/api/library/download/001412 (login) |
| BN3D-001410 | Super Shredder Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/super-shredder-chibi__BN3D-001410.jpg | https://blacknet3d.com/api/library/download/001410 (login) |
| BN3D-001409 | Mr. Freeze Arnold Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mr-freeze-arnold-chibi__BN3D-001409.jpg | https://blacknet3d.com/api/library/download/001409 (login) |
| BN3D-001408 | Freddie Mercury Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/freddie-mercury-chibi__BN3D-001408.jpg | https://blacknet3d.com/api/library/download/001408 (login) |
| BN3D-001406 | Chuck Norris Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chuck-norris-chibi__BN3D-001406.jpg | https://blacknet3d.com/api/library/download/001406 (login) |
| BN3D-001405 | Beast Boy Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/beast-boy-chibi__BN3D-001405.jpg | https://blacknet3d.com/api/library/download/001405 (login) |
| BN3D-001403 | Appa Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/appa-chibi__BN3D-001403.jpg | https://blacknet3d.com/api/library/download/001403 (login) |
| BN3D-001402 | Kraglin chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kraglin-chibi__BN3D-001402.jpg | https://blacknet3d.com/api/library/download/001402 (login) |
| BN3D-001401 | Mara Jade Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mara-jade-chibi__BN3D-001401.jpg | https://blacknet3d.com/api/library/download/001401 (login) |
| BN3D-001400 | Deathclaw Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/deathclaw-chibi__BN3D-001400.jpg | https://blacknet3d.com/api/library/download/001400 (login) |
| BN3D-001399 | Dark Helmet Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dark-helmet-chibi__BN3D-001399.jpg | https://blacknet3d.com/api/library/download/001399 (login) |
| BN3D-001397 | Judge Dredd Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/judge-dredd-chibi__BN3D-001397.jpg | https://blacknet3d.com/api/library/download/001397 (login) |
| BN3D-001396 | Slimer Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/slimer-chibi__BN3D-001396.jpg | https://blacknet3d.com/api/library/download/001396 (login) |
| BN3D-001395 | Barba Blanca Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/barba-blanca-chibi__BN3D-001395.jpg | https://blacknet3d.com/api/library/download/001395 (login) |
| BN3D-001394 | Inosuke Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/inosuke-chibi__BN3D-001394.jpg | https://blacknet3d.com/api/library/download/001394 (login) |
| BN3D-001393 | Bonney Nika Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bonney-nika-chibi__BN3D-001393.jpg | https://blacknet3d.com/api/library/download/001393 (login) |
| BN3D-001392 | Figuras chibi de Eric |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/figuras-chibi-de-eric__BN3D-001392.jpg | https://blacknet3d.com/api/library/download/001392 (login) |
| BN3D-001391 | Demogorgon Chibi Stranger Things |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/demogorgon-chibi-stranger-things__BN3D-001391.jpg | https://blacknet3d.com/api/library/download/001391 (login) |
| BN3D-001390 | Eleven Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/eleven-chibi__BN3D-001390.jpg | https://blacknet3d.com/api/library/download/001390 (login) |
| BN3D-001387 | Monstruo acorazado chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/monstruo-acorazado-chibi__BN3D-001387.jpg | https://blacknet3d.com/api/library/download/001387 (login) |
| BN3D-001385 | Michelangelo Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/michelangelo-chibi__BN3D-001385.jpg | https://blacknet3d.com/api/library/download/001385 (login) |
| BN3D-001383 | Lámpara de neón relámpago |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-neon-relampago__BN3D-001383.jpg | https://blacknet3d.com/api/library/download/001383 (login) |
| BN3D-001382 | Lámpara para mano |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-para-mano__BN3D-001382.jpg | https://blacknet3d.com/api/library/download/001382 (login) |
| BN3D-001380 | Lámpara hombre sentado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-hombre-sentado__BN3D-001380.jpg | https://blacknet3d.com/api/library/download/001380 (login) |
| BN3D-001379 | astronauta lámpara |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/astronauta-lampara__BN3D-001379.jpg | https://blacknet3d.com/api/library/download/001379 (login) |
| BN3D-001377 | Lámpara de mesa Halo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-halo__BN3D-001377.jpg | https://blacknet3d.com/api/library/download/001377 (login) |
| BN3D-001375 | Lámpara colgante Death Star explosiva personalizable |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-colgante-death-star-explosiva-personalizable__BN3D-001375.jpg | https://blacknet3d.com/api/library/download/001375 (login) |
| BN3D-001374 | Lámpara de lanzamiento del transbordador espacial |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-lanzamiento-del-transbordador-espacial__BN3D-001374.jpg | https://blacknet3d.com/api/library/download/001374 (login) |
| BN3D-001373 | Lámpara de mesa Mecha Diver |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-mecha-diver__BN3D-001373.jpg | https://blacknet3d.com/api/library/download/001373 (login) |
| BN3D-001372 | Lámpara de mesa astronauta mecha |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-astronauta-mecha__BN3D-001372.jpg | https://blacknet3d.com/api/library/download/001372 (login) |
| BN3D-001371 | Lámpara de mesa búho mecha |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-buho-mecha__BN3D-001371.jpg | https://blacknet3d.com/api/library/download/001371 (login) |
| BN3D-001369 | Lámpara de mesa Mecha Dude |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-mecha-dude__BN3D-001369.jpg | https://blacknet3d.com/api/library/download/001369 (login) |
| BN3D-001368 | Mecha Cat Lámpara de mesa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mecha-cat-lampara-de-mesa__BN3D-001368.jpg | https://blacknet3d.com/api/library/download/001368 (login) |
| BN3D-001367 | Lámpara Wavy Mesh |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-wavy-mesh__BN3D-001367.jpg | https://blacknet3d.com/api/library/download/001367 (login) |
| BN3D-001366 | Lámpara Lucent |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-lucent__BN3D-001366.jpg | https://blacknet3d.com/api/library/download/001366 (login) |
| BN3D-001365 | Lámpara de mesa de noche Aria |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-de-noche-aria__BN3D-001365.jpg | https://blacknet3d.com/api/library/download/001365 (login) |
| BN3D-001362 | Fry de Futurama |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/fry-de-futurama__BN3D-001362.jpg | https://blacknet3d.com/api/library/download/001362 (login) |
| BN3D-001361 | Bender |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bender__BN3D-001361.jpg | https://blacknet3d.com/api/library/download/001361 (login) |
| BN3D-001356 | Asterix |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/asterix__BN3D-001356.jpg | https://blacknet3d.com/api/library/download/001356 (login) |
| BN3D-001355 | Cindy No AMS para P1S | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/cindy-no-ams-para-p1s__BN3D-001355.jpg | https://blacknet3d.com/api/library/download/001355 (login) |
| BN3D-001349 | Finn toy |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/finn-toy__BN3D-001349.jpg | https://blacknet3d.com/api/library/download/001349 (login) |
| BN3D-001344 | Scorpion |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/scorpion__BN3D-001344.jpg | https://blacknet3d.com/api/library/download/001344 (login) |
| BN3D-001338 | Tsubasa Supreme |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tsubasa-supreme__BN3D-001338.jpg | https://blacknet3d.com/api/library/download/001338 (login) |
| BN3D-001337 | Captain Tsubasa Supreme Studio |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/captain-tsubasa-supreme-studio__BN3D-001337.jpg | https://blacknet3d.com/api/library/download/001337 (login) |
| BN3D-001334 | Bola tejida multipartes a escala 100 | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/bola-tejida-multipartes-a-escala-100__BN3D-001334.jpg | https://blacknet3d.com/api/library/download/001334 (login) |
| BN3D-001333 | Copa Champion tejida a escala 100% |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/copa-champion-tejida-a-escala-100__BN3D-001333.jpg | https://blacknet3d.com/api/library/download/001333 (login) |
| BN3D-001329 | Hagrid tejido multipartido a escala 50% | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/hagrid-tejido-multipartido-a-escala-50__BN3D-001329.jpg | https://blacknet3d.com/api/library/download/001329 (login) |
| BN3D-001328 | Stormtrooper tejido a escala 100% |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/stormtrooper-tejido-a-escala-100__BN3D-001328.jpg | https://blacknet3d.com/api/library/download/001328 (login) |
| BN3D-001326 | Dragonite Multipart 100% Escala | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/dragonite-multipart-100-escala__BN3D-001326.jpg | https://blacknet3d.com/api/library/download/001326 (login) |
| BN3D-001323 | Brock tejido multipart 100% escala | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/brock-tejido-multipart-100-escala__BN3D-001323.jpg | https://blacknet3d.com/api/library/download/001323 (login) |
| BN3D-001320 | Judy Hopps tejido multipartes a escala 100% | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/judy-hopps-tejido-multipartes-a-escala-100__BN3D-001320.jpg | https://blacknet3d.com/api/library/download/001320 (login) |
| BN3D-001316 | Nick Wilde tejido multipart 100% escala | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/nick-wilde-tejido-multipart-100-escala__BN3D-001316.jpg | https://blacknet3d.com/api/library/download/001316 (login) |
| BN3D-001315 | Zero a escala 100% |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/zero-a-escala-100__BN3D-001315.jpg | https://blacknet3d.com/api/library/download/001315 (login) |
| BN3D-001314 | Sirius Multipart 100% Escala | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/sirius-multipart-100-escala__BN3D-001314.jpg | https://blacknet3d.com/api/library/download/001314 (login) |
| BN3D-001312 | Shinobu tejida multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/shinobu-tejida-multipartes__BN3D-001312.jpg | https://blacknet3d.com/api/library/download/001312 (login) |
| BN3D-001311 | Venom tejido multipart 70% de escala | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/venom-tejido-multipart-70-de-escala__BN3D-001311.jpg | https://blacknet3d.com/api/library/download/001311 (login) |
| BN3D-001309 | Megaman tejido multiparte | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/megaman-tejido-multiparte__BN3D-001309.jpg | https://blacknet3d.com/api/library/download/001309 (login) |
| BN3D-001305 | Venusaur Multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/venusaur-multipart__BN3D-001305.jpg | https://blacknet3d.com/api/library/download/001305 (login) |
| BN3D-001304 | Cyndaquil tejido multiparte | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/cyndaquil-tejido-multiparte__BN3D-001304.jpg | https://blacknet3d.com/api/library/download/001304 (login) |
| BN3D-001303 | Toothless Multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/toothless-multipart__BN3D-001303.jpg | https://blacknet3d.com/api/library/download/001303 (login) |
| BN3D-001302 | Ash tejida en varias partes |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ash-tejida-en-varias-partes__BN3D-001302.jpg | https://blacknet3d.com/api/library/download/001302 (login) |
| BN3D-001301 | Totodile tejido |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/totodile-tejido__BN3D-001301.jpg | https://blacknet3d.com/api/library/download/001301 (login) |
| BN3D-001297 | Sulley Multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/sulley-multipart__BN3D-001297.jpg | https://blacknet3d.com/api/library/download/001297 (login) |
| BN3D-001295 | Pooh tejido multipartes 70% | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/pooh-tejido-multipartes-70__BN3D-001295.jpg | https://blacknet3d.com/api/library/download/001295 (login) |
| BN3D-001292 | Light Fury tejido multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/light-fury-tejido-multipart__BN3D-001292.jpg | https://blacknet3d.com/api/library/download/001292 (login) |
| BN3D-001290 | Cell tejido multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/cell-tejido-multipart__BN3D-001290.jpg | https://blacknet3d.com/api/library/download/001290 (login) |
| BN3D-001289 | Peach tejida multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/peach-tejida-multipart__BN3D-001289.jpg | https://blacknet3d.com/api/library/download/001289 (login) |
| BN3D-001285 | Tigger Tejido Multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/tigger-tejido-multipart__BN3D-001285.jpg | https://blacknet3d.com/api/library/download/001285 (login) |
| BN3D-001281 | Inuyasha tejido |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/inuyasha-tejido__BN3D-001281.jpg | https://blacknet3d.com/api/library/download/001281 (login) |
| BN3D-001280 | Fat Buu tejido |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/fat-buu-tejido__BN3D-001280.jpg | https://blacknet3d.com/api/library/download/001280 (login) |
| BN3D-001279 | Boo tejido |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/boo-tejido__BN3D-001279.jpg | https://blacknet3d.com/api/library/download/001279 (login) |
| BN3D-001273 | Cubone tejido multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/cubone-tejido-multipartes__BN3D-001273.jpg | https://blacknet3d.com/api/library/download/001273 (login) |
| BN3D-001271 | Blastoise tejido multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/blastoise-tejido-multipartes__BN3D-001271.jpg | https://blacknet3d.com/api/library/download/001271 (login) |
| BN3D-001268 | Mira Tejida Multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/mira-tejida-multipartes__BN3D-001268.jpg | https://blacknet3d.com/api/library/download/001268 (login) |
| BN3D-001267 | Rumi Huntrix de KPop Demon Hunters tejido crochet |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rumi-huntrix-de-kpop-demon-hunters-tejido-crochet__BN3D-001267.jpg | https://blacknet3d.com/api/library/download/001267 (login) |
| BN3D-001265 | Akaza Knitting Multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/akaza-knitting-multipart__BN3D-001265.jpg | https://blacknet3d.com/api/library/download/001265 (login) |
| BN3D-001263 | Minions tejido multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/minions-tejido-multipartes__BN3D-001263.jpg | https://blacknet3d.com/api/library/download/001263 (login) |
| BN3D-001262 | Demogorgon tejido multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/demogorgon-tejido-multipart__BN3D-001262.jpg | https://blacknet3d.com/api/library/download/001262 (login) |
| BN3D-001259 | Link tejido |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/link-tejido__BN3D-001259.jpg | https://blacknet3d.com/api/library/download/001259 (login) |
| BN3D-001251 | Grinch tejido |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/grinch-tejido__BN3D-001251.jpg | https://blacknet3d.com/api/library/download/001251 (login) |
| BN3D-001249 | Inosuke tejido |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/inosuke-tejido__BN3D-001249.jpg | https://blacknet3d.com/api/library/download/001249 (login) |
| BN3D-001245 | Sasuke Original |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sasuke-original__BN3D-001245.jpg | https://blacknet3d.com/api/library/download/001245 (login) |
| BN3D-001241 | Zenitsu tejido multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/zenitsu-tejido-multipartes__BN3D-001241.jpg | https://blacknet3d.com/api/library/download/001241 (login) |
| BN3D-001238 | Ron tejido multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/ron-tejido-multipartes__BN3D-001238.jpg | https://blacknet3d.com/api/library/download/001238 (login) |
| BN3D-001237 | Charmeleon tejido multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/charmeleon-tejido-multipartes__BN3D-001237.jpg | https://blacknet3d.com/api/library/download/001237 (login) |
| BN3D-001235 | Itachi Tejido Multipart Sharingan Eyes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/itachi-tejido-multipart-sharingan-eyes__BN3D-001235.jpg | https://blacknet3d.com/api/library/download/001235 (login) |
| BN3D-001234 | Tanjiro Tejido Multipart Completo | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/tanjiro-tejido-multipart-completo__BN3D-001234.jpg | https://blacknet3d.com/api/library/download/001234 (login) |
| BN3D-001230 | Placa FUL |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/placa-ful__BN3D-001230.jpg | https://blacknet3d.com/api/library/download/001230 (login) |
| BN3D-001227 | Brook tejido multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/brook-tejido-multipartes__BN3D-001227.jpg | https://blacknet3d.com/api/library/download/001227 (login) |
| BN3D-001226 | Mike Multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/mike-multipart__BN3D-001226.jpg | https://blacknet3d.com/api/library/download/001226 (login) |
| BN3D-001224 | Bingo tejido multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/bingo-tejido-multipart__BN3D-001224.jpg | https://blacknet3d.com/api/library/download/001224 (login) |
| BN3D-001218 | Knitted Knuckles |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/knitted-knuckles__BN3D-001218.jpg | https://blacknet3d.com/api/library/download/001218 (login) |
| BN3D-001217 | Colas tejidas de estudio |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/colas-tejidas-de-estudio__BN3D-001217.jpg | https://blacknet3d.com/api/library/download/001217 (login) |
| BN3D-001216 | Shadow tejido para soporte |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/shadow-tejido-para-soporte__BN3D-001216.jpg | https://blacknet3d.com/api/library/download/001216 (login) |
| BN3D-001213 | Angel tejido a crochet |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/angel-tejido-a-crochet__BN3D-001213.jpg | https://blacknet3d.com/api/library/download/001213 (login) |
| BN3D-001209 | Blastoise |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/blastoise__BN3D-001209.jpg | https://blacknet3d.com/api/library/download/001209 (login) |
| BN3D-001207 | Catbot |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/catbot__BN3D-001207.jpg | https://blacknet3d.com/api/library/download/001207 (login) |
| BN3D-001206 | Dogobot |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dogobot__BN3D-001206.jpg | https://blacknet3d.com/api/library/download/001206 (login) |
| BN3D-001205 | Octobot |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/octobot__BN3D-001205.jpg | https://blacknet3d.com/api/library/download/001205 (login) |
| BN3D-001204 | DinoBOT Egg |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dinobot-egg__BN3D-001204.jpg | https://blacknet3d.com/api/library/download/001204 (login) |
| BN3D-001203 | Rabbitbot |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rabbitbot__BN3D-001203.jpg | https://blacknet3d.com/api/library/download/001203 (login) |
| BN3D-001201 | Unicornbot |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/unicornbot__BN3D-001201.jpg | https://blacknet3d.com/api/library/download/001201 (login) |
| BN3D-001200 | BOT-Rex |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bot-rex__BN3D-001200.jpg | https://blacknet3d.com/api/library/download/001200 (login) |
| BN3D-001199 | Soporte para llave F40 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-llave-f40__BN3D-001199.jpg | https://blacknet3d.com/api/library/download/001199 (login) |
| BN3D-001198 | Álbum de fotos instantáneas de escritorio con carpeta abierta |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/album-de-fotos-instantaneas-de-escritorio-con-carpeta-abierta__BN3D-001198.jpg | https://blacknet3d.com/api/library/download/001198 (login) |
| BN3D-001197 | Michael Jackson definitivo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/michael-jackson-definitivo__BN3D-001197.jpg | https://blacknet3d.com/api/library/download/001197 (login) |
| BN3D-001196 | TAZ FLASH H2D |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/taz-flash-h2d__BN3D-001196.jpg | https://blacknet3d.com/api/library/download/001196 (login) |
| BN3D-001189 | Michael Jackson estilo Funko |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/michael-jackson-estilo-funko__BN3D-001189.jpg | https://blacknet3d.com/api/library/download/001189 (login) |
| BN3D-001184 | Llavero FIFA |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-fifa__BN3D-001184.jpg | https://blacknet3d.com/api/library/download/001184 (login) |
| BN3D-001183 | Gt3 RS soporte para llaves Porsche |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gt3-rs-soporte-para-llaves-porsche__BN3D-001183.jpg | https://blacknet3d.com/api/library/download/001183 (login) |
| BN3D-001179 | Kamui Shiryu |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kamui-shiryu__BN3D-001179.jpg | https://blacknet3d.com/api/library/download/001179 (login) |
| BN3D-001178 | Aioria León |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/aioria-leon__BN3D-001178.jpg | https://blacknet3d.com/api/library/download/001178 (login) |
| BN3D-001177 | Shaina |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/shaina__BN3D-001177.jpg | https://blacknet3d.com/api/library/download/001177 (login) |
| BN3D-001176 | Cavaleiros Funko — Caballeros del Zodíaco |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cavaleiros-funko-caballeros-del-zodiaco__BN3D-001176.jpg | https://blacknet3d.com/api/library/download/001176 (login) |
| BN3D-001171 | Escultura de Hyoga Sekai 2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/escultura-de-hyoga-sekai-2__BN3D-001171.jpg | https://blacknet3d.com/api/library/download/001171 (login) |
| BN3D-001170 | Saint Seiya — Marin Eagle |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/saint-seiya-marin-eagle__BN3D-001170.jpg | https://blacknet3d.com/api/library/download/001170 (login) |
| BN3D-001169 | Pegaso LA |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pegaso-la__BN3D-001169.jpg | https://blacknet3d.com/api/library/download/001169 (login) |
| BN3D-001168 | Shion Aries |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/shion-aries__BN3D-001168.jpg | https://blacknet3d.com/api/library/download/001168 (login) |
| BN3D-001167 | Aries Mu |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/aries-mu__BN3D-001167.jpg | https://blacknet3d.com/api/library/download/001167 (login) |
| BN3D-001165 | Camus de Acuario |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/camus-de-acuario__BN3D-001165.jpg | https://blacknet3d.com/api/library/download/001165 (login) |
| BN3D-001164 | Máscara de la Muerte Cáncer |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-de-la-muerte-cancer__BN3D-001164.jpg | https://blacknet3d.com/api/library/download/001164 (login) |
| BN3D-001163 | Joven Libra Dohko de Saint Seiya |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/joven-libra-dohko-de-saint-seiya__BN3D-001163.jpg | https://blacknet3d.com/api/library/download/001163 (login) |
| BN3D-001162 | TIE Advanced Kit Card |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tie-advanced-kit-card__BN3D-001162.jpg | https://blacknet3d.com/api/library/download/001162 (login) |
| BN3D-001160 | Mantis rezadora articulada |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mantis-rezadora-articulada__BN3D-001160.jpg | https://blacknet3d.com/api/library/download/001160 (login) |
| BN3D-001159 | Mantis articulada |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mantis-articulada__BN3D-001159.jpg | https://blacknet3d.com/api/library/download/001159 (login) |
| BN3D-001156 | Esqueleto de Giganotosaurus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/esqueleto-de-giganotosaurus__BN3D-001156.jpg | https://blacknet3d.com/api/library/download/001156 (login) |
| BN3D-001155 | Ceratosaurus articulado flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ceratosaurus-articulado-flexi__BN3D-001155.jpg | https://blacknet3d.com/api/library/download/001155 (login) |
| BN3D-001154 | Supercroc Color |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/supercroc-color__BN3D-001154.jpg | https://blacknet3d.com/api/library/download/001154 (login) |
| BN3D-001149 | Dino Velociraptor Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dino-velociraptor-flexi__BN3D-001149.jpg | https://blacknet3d.com/api/library/download/001149 (login) |
| BN3D-001145 | T-Rex esqueleto articulado flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/t-rex-esqueleto-articulado-flexi__BN3D-001145.jpg | https://blacknet3d.com/api/library/download/001145 (login) |
| BN3D-001141 | Caixa Figurinhas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caixa-figurinhas__BN3D-001141.jpg | https://blacknet3d.com/api/library/download/001141 (login) |
| BN3D-001136 | Helldiver AR-23 Gun |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/helldiver-ar-23-gun__BN3D-001136.jpg | https://blacknet3d.com/api/library/download/001136 (login) |
| BN3D-001133 | TMNT Tortuga Ninja — Michelangelo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tmnt-tortuga-ninja-michelangelo__BN3D-001133.jpg | https://blacknet3d.com/api/library/download/001133 (login) |
| BN3D-001130 | Bowl de snacks con balón de fútbol |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bowl-de-snacks-con-balon-de-futbol__BN3D-001130.jpg | https://blacknet3d.com/api/library/download/001130 (login) |
| BN3D-001128 | He-Man |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/he-man__BN3D-001128.jpg | https://blacknet3d.com/api/library/download/001128 (login) |
| BN3D-001124 | Lámpara de mesa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa__BN3D-001124.jpg | https://blacknet3d.com/api/library/download/001124 (login) |
| BN3D-001121 | Tao Pai Pai Tronco |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tao-pai-pai-tronco__BN3D-001121.jpg | https://blacknet3d.com/api/library/download/001121 (login) |
| BN3D-001117 | Lámpara fluida con difusor interno |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-fluida-con-difusor-interno__BN3D-001117.jpg | https://blacknet3d.com/api/library/download/001117 (login) |
| BN3D-001115 | Majin Boo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/majin-boo__BN3D-001115.jpg | https://blacknet3d.com/api/library/download/001115 (login) |
| BN3D-001112 | Bewitched |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bewitched__BN3D-001112.jpg | https://blacknet3d.com/api/library/download/001112 (login) |
| BN3D-001111 | Casco de Woody |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-de-woody__BN3D-001111.jpg | https://blacknet3d.com/api/library/download/001111 (login) |
| BN3D-001109 | Casco Red Ranger |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-red-ranger__BN3D-001109.jpg | https://blacknet3d.com/api/library/download/001109 (login) |
| BN3D-001108 | Casco clásico de Galactus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-clasico-de-galactus__BN3D-001108.jpg | https://blacknet3d.com/api/library/download/001108 (login) |
| BN3D-001107 | Megatron One Mask |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/megatron-one-mask__BN3D-001107.jpg | https://blacknet3d.com/api/library/download/001107 (login) |
| BN3D-001106 | Máscara de Janemba |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-de-janemba__BN3D-001106.jpg | https://blacknet3d.com/api/library/download/001106 (login) |
| BN3D-001105 | Casco de Optimus Primal |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-de-optimus-primal__BN3D-001105.jpg | https://blacknet3d.com/api/library/download/001105 (login) |
| BN3D-001104 | Máscara de Spawn |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-de-spawn__BN3D-001104.jpg | https://blacknet3d.com/api/library/download/001104 (login) |
| BN3D-001102 | Espada de Spawn |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/espada-de-spawn__BN3D-001102.jpg | https://blacknet3d.com/api/library/download/001102 (login) |
| BN3D-001098 | Kit card Nissan Skyline GT-R R33 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kit-card-nissan-skyline-gt-r-r33__BN3D-001098.jpg | https://blacknet3d.com/api/library/download/001098 (login) |
| BN3D-001094 | Ariane 6 kit card |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ariane-6-kit-card__BN3D-001094.jpg | https://blacknet3d.com/api/library/download/001094 (login) |
| BN3D-001093 | Mitsubishi Lancer Evolution 4 Kit Card completo de una sola color |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mitsubishi-lancer-evolution-4-kit-card-completo-de-una-sola-color__BN3D-001093.jpg | https://blacknet3d.com/api/library/download/001093 (login) |
| BN3D-001092 | VW T1 Bus Kit Card completo de una sola color |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vw-t1-bus-kit-card-completo-de-una-sola-color__BN3D-001092.jpg | https://blacknet3d.com/api/library/download/001092 (login) |
| BN3D-001089 | Dodge Challenger |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dodge-challenger__BN3D-001089.jpg | https://blacknet3d.com/api/library/download/001089 (login) |
| BN3D-001087 | Toy Story — Soporte para lata térmica Koozie |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/toy-story-soporte-para-lata-termica-koozie__BN3D-001087.jpg | https://blacknet3d.com/api/library/download/001087 (login) |
| BN3D-001085 | Dale Chipmunk Urban Vibes Edition estilo callejero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dale-chipmunk-urban-vibes-edition-estilo-callejero__BN3D-001085.jpg | https://blacknet3d.com/api/library/download/001085 (login) |
| BN3D-001080 | Iguana articulada para llavero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/iguana-articulada-para-llavero__BN3D-001080.jpg | https://blacknet3d.com/api/library/download/001080 (login) |
| BN3D-001079 | Jesús |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jesus__BN3D-001079.jpg | https://blacknet3d.com/api/library/download/001079 (login) |
| BN3D-001078 | Queen Marika de Elden Ring |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/queen-marika-de-elden-ring__BN3D-001078.jpg | https://blacknet3d.com/api/library/download/001078 (login) |
| BN3D-001074 | Batwoman 2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/batwoman-2__BN3D-001074.jpg | https://blacknet3d.com/api/library/download/001074 (login) |
| BN3D-001073 | Figura de Venom |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/figura-de-venom__BN3D-001073.jpg | https://blacknet3d.com/api/library/download/001073 (login) |
| BN3D-001071 | Lámpara superior |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-superior__BN3D-001071.jpg | https://blacknet3d.com/api/library/download/001071 (login) |
| BN3D-001069 | La Bella y la Bestia |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/la-bella-y-la-bestia__BN3D-001069.jpg | https://blacknet3d.com/api/library/download/001069 (login) |
| BN3D-001068 | Llaverero de Jessie |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llaverero-de-jessie__BN3D-001068.jpg | https://blacknet3d.com/api/library/download/001068 (login) |
| BN3D-001065 | Lola Jessica |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lola-jessica__BN3D-001065.jpg | https://blacknet3d.com/api/library/download/001065 (login) |
| BN3D-001061 | Popcorn buzz No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/popcorn-buzz-no-ams__BN3D-001061.jpg | https://blacknet3d.com/api/library/download/001061 (login) |
| BN3D-001060 | Flash multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/flash-multipart__BN3D-001060.jpg | https://blacknet3d.com/api/library/download/001060 (login) |
| BN3D-001056 | Raiden fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/raiden-fan-art-no-ams-multiparts__BN3D-001056.jpg | https://blacknet3d.com/api/library/download/001056 (login) |
| BN3D-001055 | Moon Knight fan art sin AMS multipiezas | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/moon-knight-fan-art-sin-ams-multipiezas__BN3D-001055.jpg | https://blacknet3d.com/api/library/download/001055 (login) |
| BN3D-001054 | Kratos – El fantasma de Esparta |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kratos-el-fantasma-de-esparta__BN3D-001054.jpg | https://blacknet3d.com/api/library/download/001054 (login) |
| BN3D-001051 | Haalan Majin |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/haalan-majin__BN3D-001051.jpg | https://blacknet3d.com/api/library/download/001051 (login) |
| BN3D-001049 | Daniel el Travieso |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/daniel-el-travieso__BN3D-001049.jpg | https://blacknet3d.com/api/library/download/001049 (login) |
| BN3D-001047 | Daffy Duck como Kratos |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/daffy-duck-como-kratos__BN3D-001047.jpg | https://blacknet3d.com/api/library/download/001047 (login) |
| BN3D-001046 | Kaws Money Maker |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kaws-money-maker__BN3D-001046.jpg | https://blacknet3d.com/api/library/download/001046 (login) |
| BN3D-001042 | Puzzle de delfín Montessori |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/puzzle-de-delfin-montessori__BN3D-001042.jpg | https://blacknet3d.com/api/library/download/001042 (login) |
| BN3D-001038 | Loro rompecabezas Montessori |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/loro-rompecabezas-montessori__BN3D-001038.jpg | https://blacknet3d.com/api/library/download/001038 (login) |
| BN3D-001034 | Puzzle de rinoceronte |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/puzzle-de-rinoceronte__BN3D-001034.jpg | https://blacknet3d.com/api/library/download/001034 (login) |
| BN3D-001033 | Garage para llave de auto HW Car Key 4.0 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/garage-para-llave-de-auto-hw-car-key-4-0__BN3D-001033.jpg | https://blacknet3d.com/api/library/download/001033 (login) |
| BN3D-001029 | Squeeze para tubo mejorado patrón estándar |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/squeeze-para-tubo-mejorado-patron-estandar__BN3D-001029.jpg | https://blacknet3d.com/api/library/download/001029 (login) |
| BN3D-001028 | Anime Girls — Sailor Moon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/anime-girls-sailor-moon__BN3D-001028.jpg | https://blacknet3d.com/api/library/download/001028 (login) |
| BN3D-001026 | herramienta de limpieza para cargador |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/herramienta-de-limpieza-para-cargador__BN3D-001026.jpg | https://blacknet3d.com/api/library/download/001026 (login) |
| BN3D-001024 | Retro Console Clickers actualizado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/retro-console-clickers-actualizado__BN3D-001024.jpg | https://blacknet3d.com/api/library/download/001024 (login) |
| BN3D-001023 | Máscara de Subzero MK1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-de-subzero-mk1__BN3D-001023.jpg | https://blacknet3d.com/api/library/download/001023 (login) |
| BN3D-001022 | Casco Abyss de Arc Raiders |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-abyss-de-arc-raiders__BN3D-001022.jpg | https://blacknet3d.com/api/library/download/001022 (login) |
| BN3D-001021 | Casco Dead Space Remake |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-dead-space-remake__BN3D-001021.jpg | https://blacknet3d.com/api/library/download/001021 (login) |
| BN3D-001020 | Armadura de soldado Kaiju N8 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/armadura-de-soldado-kaiju-n8__BN3D-001020.jpg | https://blacknet3d.com/api/library/download/001020 (login) |
| BN3D-001019 | Bastón de Lady Loki |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/baston-de-lady-loki__BN3D-001019.jpg | https://blacknet3d.com/api/library/download/001019 (login) |
| BN3D-001016 | Anduin Wrynn: conjunto de armadura completa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/anduin-wrynn-conjunto-de-armadura-completa__BN3D-001016.jpg | https://blacknet3d.com/api/library/download/001016 (login) |
| BN3D-001015 | Tiara de Pegaso |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tiara-de-pegaso__BN3D-001015.jpg | https://blacknet3d.com/api/library/download/001015 (login) |
| BN3D-001014 | Casco de Seia |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-de-seia__BN3D-001014.jpg | https://blacknet3d.com/api/library/download/001014 (login) |
| BN3D-001013 | Casco de Tauro Saint Seiya |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-de-tauro-saint-seiya__BN3D-001013.jpg | https://blacknet3d.com/api/library/download/001013 (login) |
| BN3D-001012 | Casco de infantería SM2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-de-infanteria-sm2__BN3D-001012.jpg | https://blacknet3d.com/api/library/download/001012 (login) |
| BN3D-001010 | Casco de Mister Fantastic |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-de-mister-fantastic__BN3D-001010.jpg | https://blacknet3d.com/api/library/download/001010 (login) |
| BN3D-001009 | Casco Loki Rivals |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-loki-rivals__BN3D-001009.jpg | https://blacknet3d.com/api/library/download/001009 (login) |
| BN3D-001006 | Casco Doom Sentinel |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-doom-sentinel__BN3D-001006.jpg | https://blacknet3d.com/api/library/download/001006 (login) |
| BN3D-001005 | Casco de Mega Man |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-de-mega-man__BN3D-001005.jpg | https://blacknet3d.com/api/library/download/001005 (login) |
| BN3D-001003 | Brazo de Winter Soldier Rivals |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/brazo-de-winter-soldier-rivals__BN3D-001003.jpg | https://blacknet3d.com/api/library/download/001003 (login) |
| BN3D-001001 | Casco Akatosh |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-akatosh__BN3D-001001.jpg | https://blacknet3d.com/api/library/download/001001 (login) |
| BN3D-001000 | Máscara cómic de Bane |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-comic-de-bane__BN3D-001000.jpg | https://blacknet3d.com/api/library/download/001000 (login) |
| BN3D-000999 | Casco PikaPool |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-pikapool__BN3D-000999.jpg | https://blacknet3d.com/api/library/download/000999 (login) |
| BN3D-000992 | Máscara de Flash de la película |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-de-flash-de-la-pelicula__BN3D-000992.jpg | https://blacknet3d.com/api/library/download/000992 (login) |
| BN3D-000990 | Armadura de Libra Myth Cloth |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/armadura-de-libra-myth-cloth__BN3D-000990.jpg | https://blacknet3d.com/api/library/download/000990 (login) |
| BN3D-000989 | Casco de Great Saiyaman |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-de-great-saiyaman__BN3D-000989.jpg | https://blacknet3d.com/api/library/download/000989 (login) |
| BN3D-000988 | Armadura de Darth Revan |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/armadura-de-darth-revan__BN3D-000988.jpg | https://blacknet3d.com/api/library/download/000988 (login) |
| BN3D-000987 | Casco Ninjetti Falcon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-ninjetti-falcon__BN3D-000987.jpg | https://blacknet3d.com/api/library/download/000987 (login) |
| BN3D-000985 | Casco Firebird rosa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-firebird-rosa__BN3D-000985.jpg | https://blacknet3d.com/api/library/download/000985 (login) |
| BN3D-000475 | Mega Scizor |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mega-scizor__BN3D-000475.jpg | https://blacknet3d.com/api/library/download/000475 (login) |
| BN3D-000468 | Trubbish |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/trubbish__BN3D-000468.jpg | https://blacknet3d.com/api/library/download/000468 (login) |
| BN3D-000417 | Print3dworld |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/print3dworld__BN3D-000417.jpg | https://blacknet3d.com/api/library/download/000417 (login) |

#### Not commercialisable: protected brand (225)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004445 | Lucia CWP |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/lucia-cwp__BN3D-004445.jpg | https://blacknet3d.com/api/library/download/004445 (login) |
| BN3D-004443 | Yusuke Urameshi |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/yusuke-urameshi__BN3D-004443.jpg | https://blacknet3d.com/api/library/download/004443 (login) |
| BN3D-004442 | Kazuma Kuwabara |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/kazuma-kuwabara__BN3D-004442.jpg | https://blacknet3d.com/api/library/download/004442 (login) |
| BN3D-004441 | Kurama |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/kurama__BN3D-004441.jpg | https://blacknet3d.com/api/library/download/004441 (login) |
| BN3D-004440 | Hiei |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/hiei__BN3D-004440.jpg | https://blacknet3d.com/api/library/download/004440 (login) |
| BN3D-004439 | Jotaro |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/jotaro__BN3D-004439.jpg | https://blacknet3d.com/api/library/download/004439 (login) |
| BN3D-004435 | Ellie |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/ellie__BN3D-004435.jpg | https://blacknet3d.com/api/library/download/004435 (login) |
| BN3D-004434 | Cal Hampton |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/cal-hampton__BN3D-004434.jpg | https://blacknet3d.com/api/library/download/004434 (login) |
| BN3D-004430 | Figura de Rapunzel y Pascal |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/figura-de-rapunzel-y-pascal__BN3D-004430.jpg | https://blacknet3d.com/api/library/download/004430 (login) |
| BN3D-004428 | Lucía Caminos GTA VI sin AMS multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/12/lucia-caminos-gta-vi-sin-ams-multipart__BN3D-004428.jpg | https://blacknet3d.com/api/library/download/004428 (login) |
| BN3D-004427 | Mandy GTA 6 |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/mandy-gta-6__BN3D-004427.jpg | https://blacknet3d.com/api/library/download/004427 (login) |
| BN3D-004426 | Michael GTA V |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/michael-gta-v__BN3D-004426.jpg | https://blacknet3d.com/api/library/download/004426 (login) |
| BN3D-004415 | soporte para barra de armario |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/soporte-para-barra-de-armario__BN3D-004415.jpg | https://blacknet3d.com/api/library/download/004415 (login) |
| BN3D-004410 | Batman Card de colección |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/batman-card-de-coleccion__BN3D-004410.jpg | https://blacknet3d.com/api/library/download/004410 (login) |
| BN3D-004399 | Jason Duval y Lucia Caminos de GTA VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/jason-duval-y-lucia-caminos-de-gta-vi__BN3D-004399.jpg | https://blacknet3d.com/api/library/download/004399 (login) |
| BN3D-004398 | Jason GTA VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/jason-gta-vi__BN3D-004398.jpg | https://blacknet3d.com/api/library/download/004398 (login) |
| BN3D-004397 | Lucia No AMS M | yes | No | https://blacknet3d.com/wp-content/uploads/2026/12/lucia-no-ams-m__BN3D-004397.jpg | https://blacknet3d.com/api/library/download/004397 (login) |
| BN3D-004395 | Lucia Caminos |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/lucia-caminos__BN3D-004395.jpg | https://blacknet3d.com/api/library/download/004395 (login) |
| BN3D-004394 | Jason Duval GTA VI No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/12/jason-duval-gta-vi-no-ams__BN3D-004394.jpg | https://blacknet3d.com/api/library/download/004394 (login) |
| BN3D-004381 | Zelda Ocarina of Time despiece |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/zelda-ocarina-of-time-despiece__BN3D-004381.jpg | https://blacknet3d.com/api/library/download/004381 (login) |
| BN3D-004380 | Mandy de GTA VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/mandy-de-gta-vi__BN3D-004380.jpg | https://blacknet3d.com/api/library/download/004380 (login) |
| BN3D-004374 | Base para dock de Nintendo con Zelda, Pikmin y One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/base-para-dock-de-nintendo-con-zelda-pikmin-y-one-piece__BN3D-004374.jpg | https://blacknet3d.com/api/library/download/004374 (login) |
| BN3D-004358 | Grand Theft Auto VI – No molestes GTA 6 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/grand-theft-auto-vi-no-molestes-gta-6__BN3D-004358.jpg | https://blacknet3d.com/api/library/download/004358 (login) |
| BN3D-004357 | Disco GTA VI Fan Art Atardecer |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/disco-gta-vi-fan-art-atardecer__BN3D-004357.jpg | https://blacknet3d.com/api/library/download/004357 (login) |
| BN3D-004356 | Disco GTA VI Fan Art Mujer de Vice City |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/disco-gta-vi-fan-art-mujer-de-vice-city__BN3D-004356.jpg | https://blacknet3d.com/api/library/download/004356 (login) |
| BN3D-004354 | GTA VI — PS5 Disco en relieve |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/gta-vi-ps5-disco-en-relieve__BN3D-004354.jpg | https://blacknet3d.com/api/library/download/004354 (login) |
| BN3D-004353 | Llaveros colección GTA VI Rockstar — Vice City |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/llaveros-coleccion-gta-vi-rockstar-vice-city__BN3D-004353.jpg | https://blacknet3d.com/api/library/download/004353 (login) |
| BN3D-004352 | Jason Duval GTA6 – Figura 3D estilizada |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/jason-duval-gta6-figura-3d-estilizada__BN3D-004352.jpg | https://blacknet3d.com/api/library/download/004352 (login) |
| BN3D-004351 | Bolsa de dinero bolso de viaje alcancía de GTA 6 — cierre de giro |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/bolsa-de-dinero-bolso-de-viaje-alcancia-de-gta-6-cierre-de-giro__BN3D-004351.jpg | https://blacknet3d.com/api/library/download/004351 (login) |
| BN3D-004350 | Soporte para mando DualSense de PS5 inspirado en GTA VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-mando-dualsense-de-ps5-inspirado-en-gta-vi__BN3D-004350.jpg | https://blacknet3d.com/api/library/download/004350 (login) |
| BN3D-004349 | Macca el Caimán – Pose Relajada / Figura de fan de GTA VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/macca-el-caiman-pose-relajada-figura-de-fan-de-gta-vi__BN3D-004349.jpg | https://blacknet3d.com/api/library/download/004349 (login) |
| BN3D-004347 | Puños de Bronce Edición GTA 6 — Puño de Hierro |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/punos-de-bronce-edicion-gta-6-puno-de-hierro__BN3D-004347.jpg | https://blacknet3d.com/api/library/download/004347 (login) |
| BN3D-004346 | GTA 6 granada giratoria fidget |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/gta-6-granada-giratoria-fidget__BN3D-004346.jpg | https://blacknet3d.com/api/library/download/004346 (login) |
| BN3D-004345 | Llavero GTA IV |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/llavero-gta-iv__BN3D-004345.jpg | https://blacknet3d.com/api/library/download/004345 (login) |
| BN3D-004344 | Placa frontal para PS5 — GTA VI Macca the Gator |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/placa-frontal-para-ps5-gta-vi-macca-the-gator__BN3D-004344.jpg | https://blacknet3d.com/api/library/download/004344 (login) |
| BN3D-004343 | GTA 6 — Perfiles Criminales — Juego de llaveros |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/gta-6-perfiles-criminales-juego-de-llaveros__BN3D-004343.jpg | https://blacknet3d.com/api/library/download/004343 (login) |
| BN3D-004342 | GTA VI — Jason Duval / Inserto frontal para PS5 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/gta-vi-jason-duval-inserto-frontal-para-ps5__BN3D-004342.jpg | https://blacknet3d.com/api/library/download/004342 (login) |
| BN3D-004340 | Arte de pared de vitral de GTA VI Vice City |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/arte-de-pared-de-vitral-de-gta-vi-vice-city__BN3D-004340.jpg | https://blacknet3d.com/api/library/download/004340 (login) |
| BN3D-004338 | Placa frontal para PS5 y PS5 Slim de GTA VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/placa-frontal-para-ps5-y-ps5-slim-de-gta-vi__BN3D-004338.jpg | https://blacknet3d.com/api/library/download/004338 (login) |
| BN3D-004337 | GTA VI — Eclipse de Brian inserto frontal para PS5 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/gta-vi-eclipse-de-brian-inserto-frontal-para-ps5__BN3D-004337.jpg | https://blacknet3d.com/api/library/download/004337 (login) |
| BN3D-004336 | Figura de Jason y Lucia de GTA6 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/figura-de-jason-y-lucia-de-gta6__BN3D-004336.jpg | https://blacknet3d.com/api/library/download/004336 (login) |
| BN3D-004335 | Lucia GTA VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/lucia-gta-vi__BN3D-004335.jpg | https://blacknet3d.com/api/library/download/004335 (login) |
| BN3D-004334 | Lucia Caminos de Grand Theft Auto VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/lucia-caminos-de-grand-theft-auto-vi__BN3D-004334.jpg | https://blacknet3d.com/api/library/download/004334 (login) |
| BN3D-004314 | Jason Duval |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/jason-duval__BN3D-004314.jpg | https://blacknet3d.com/api/library/download/004314 (login) |
| BN3D-004313 | Llavero set estilo GTA 6 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/llavero-set-estilo-gta-6__BN3D-004313.jpg | https://blacknet3d.com/api/library/download/004313 (login) |
| BN3D-004312 | Figura de Peach Rogue GTA VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/figura-de-peach-rogue-gta-vi__BN3D-004312.jpg | https://blacknet3d.com/api/library/download/004312 (login) |
| BN3D-004309 | Soporte para control GTA6 V2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-control-gta6-v2__BN3D-004309.jpg | https://blacknet3d.com/api/library/download/004309 (login) |
| BN3D-004308 | Soporte universal para control PS5 y Xbox GTA VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-universal-para-control-ps5-y-xbox-gta-vi__BN3D-004308.jpg | https://blacknet3d.com/api/library/download/004308 (login) |
| BN3D-004306 | GTA VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/gta-vi__BN3D-004306.jpg | https://blacknet3d.com/api/library/download/004306 (login) |
| BN3D-004301 | Logo GTA 6 para PS5 Pro color |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/logo-gta-6-para-ps5-pro-color__BN3D-004301.jpg | https://blacknet3d.com/api/library/download/004301 (login) |
| BN3D-004299 | Caneca GTA |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/caneca-gta__BN3D-004299.jpg | https://blacknet3d.com/api/library/download/004299 (login) |
| BN3D-004262 | Pósters de GTA 6 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/posters-de-gta-6__BN3D-004262.jpg | https://blacknet3d.com/api/library/download/004262 (login) |
| BN3D-004259 | Figura Peach de GTA VI en versiones NSFW y SFW |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/figura-peach-de-gta-vi-en-versiones-nsfw-y-sfw__BN3D-004259.jpg | https://blacknet3d.com/api/library/download/004259 (login) |
| BN3D-004187 | Arte de pared HUD de GTA |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/arte-de-pared-hud-de-gta__BN3D-004187.jpg | https://blacknet3d.com/api/library/download/004187 (login) |
| BN3D-004186 | Link de The Legend of Zelda |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/link-de-the-legend-of-zelda__BN3D-004186.jpg | https://blacknet3d.com/api/library/download/004186 (login) |
| BN3D-004165 | Mickey mecánico |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/mickey-mecanico__BN3D-004165.jpg | https://blacknet3d.com/api/library/download/004165 (login) |
| BN3D-004163 | Sirius Black de Harry Potter |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/sirius-black-de-harry-potter__BN3D-004163.jpg | https://blacknet3d.com/api/library/download/004163 (login) |
| BN3D-004152 | Varita mágica Sonic |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-sonic__BN3D-004152.jpg | https://blacknet3d.com/api/library/download/004152 (login) |
| BN3D-004128 | Varita mágica giratoria de Superman |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-superman__BN3D-004128.jpg | https://blacknet3d.com/api/library/download/004128 (login) |
| BN3D-004127 | Varita giratoria Spiderman |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varita-giratoria-spiderman__BN3D-004127.jpg | https://blacknet3d.com/api/library/download/004127 (login) |
| BN3D-004097 | Spongebob y Luffy |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/spongebob-y-luffy__BN3D-004097.jpg | https://blacknet3d.com/api/library/download/004097 (login) |
| BN3D-004005 | Spider de The Breach |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/spider-de-the-breach__BN3D-004005.jpg | https://blacknet3d.com/api/library/download/004005 (login) |
| BN3D-003991 | Zoro de One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/zoro-de-one-piece__BN3D-003991.jpg | https://blacknet3d.com/api/library/download/003991 (login) |
| BN3D-003958 | Mario Forrest Gump |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/mario-forrest-gump__BN3D-003958.jpg | https://blacknet3d.com/api/library/download/003958 (login) |
| BN3D-003947 | Traje completo Sengoku White Ranger |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/traje-completo-sengoku-white-ranger__BN3D-003947.jpg | https://blacknet3d.com/api/library/download/003947 (login) |
| BN3D-003752 | Stitch Mimikyu fan art multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/stitch-mimikyu-fan-art-multiparts__BN3D-003752.jpg | https://blacknet3d.com/api/library/download/003752 (login) |
| BN3D-003731 | Dodge GTA VI para PS5 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/dodge-gta-vi-para-ps5__BN3D-003731.jpg | https://blacknet3d.com/api/library/download/003731 (login) |
| BN3D-003729 | Soporte para teléfono GTA 6 con 3 placas |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-telefono-gta-6-con-3-placas__BN3D-003729.jpg | https://blacknet3d.com/api/library/download/003729 (login) |
| BN3D-003728 | Logo GTA6 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/logo-gta6__BN3D-003728.jpg | https://blacknet3d.com/api/library/download/003728 (login) |
| BN3D-003720 | The Last of Us |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/the-last-of-us__BN3D-003720.jpg | https://blacknet3d.com/api/library/download/003720 (login) |
| BN3D-003717 | Bolígrafo fidget de Batman con tapa giratoria |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/boligrafo-fidget-de-batman-con-tapa-giratoria__BN3D-003717.jpg | https://blacknet3d.com/api/library/download/003717 (login) |
| BN3D-003716 | Chibi Joker |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/chibi-joker__BN3D-003716.jpg | https://blacknet3d.com/api/library/download/003716 (login) |
| BN3D-003713 | Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/batman__BN3D-003713.jpg | https://blacknet3d.com/api/library/download/003713 (login) |
| BN3D-003705 | Mario NES Console mecha robot No AMS multi part | yes | No | https://blacknet3d.com/wp-content/uploads/2026/10/mario-nes-console-mecha-robot-no-ams-multi-part__BN3D-003705.jpg | https://blacknet3d.com/api/library/download/003705 (login) |
| BN3D-003703 | Mario Diorama multiparts 34 cm No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/10/mario-diorama-multiparts-34-cm-no-ams__BN3D-003703.jpg | https://blacknet3d.com/api/library/download/003703 (login) |
| BN3D-003661 | Mario Basket |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/mario-basket__BN3D-003661.jpg | https://blacknet3d.com/api/library/download/003661 (login) |
| BN3D-003648 | Soporte para Nintendo Switch Kraken |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-nintendo-switch-kraken__BN3D-003648.jpg | https://blacknet3d.com/api/library/download/003648 (login) |
| BN3D-003532 | Mario No AMS Altura 15 cm | yes | No | https://blacknet3d.com/wp-content/uploads/2026/10/mario-no-ams-altura-15-cm__BN3D-003532.jpg | https://blacknet3d.com/api/library/download/003532 (login) |
| BN3D-003460 | Mihawk |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/mihawk__BN3D-003460.jpg | https://blacknet3d.com/api/library/download/003460 (login) |
| BN3D-003438 | Taz de Looney Tunes |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/taz-de-looney-tunes__BN3D-003438.jpg | https://blacknet3d.com/api/library/download/003438 (login) |
| BN3D-003421 | Batman CW |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/batman-cw__BN3D-003421.jpg | https://blacknet3d.com/api/library/download/003421 (login) |
| BN3D-003402 | Stitch personaje listo para corte |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/stitch-personaje-listo-para-corte__BN3D-003402.jpg | https://blacknet3d.com/api/library/download/003402 (login) |
| BN3D-003399 | Mario samurái fan art No AMS multi parte | yes | No | https://blacknet3d.com/wp-content/uploads/2026/09/mario-samurai-fan-art-no-ams-multi-parte__BN3D-003399.jpg | https://blacknet3d.com/api/library/download/003399 (login) |
| BN3D-003385 | Batman Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/batman-chibi__BN3D-003385.jpg | https://blacknet3d.com/api/library/download/003385 (login) |
| BN3D-003356 | Mickey calabaza de Halloween |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/mickey-calabaza-de-halloween__BN3D-003356.jpg | https://blacknet3d.com/api/library/download/003356 (login) |
| BN3D-003279 | Marionette (Micronauts) |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/marionette-micronauts__BN3D-003279.jpg | https://blacknet3d.com/api/library/download/003279 (login) |
| BN3D-003278 | Ash y Pikachu |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/ash-y-pikachu__BN3D-003278.jpg | https://blacknet3d.com/api/library/download/003278 (login) |
| BN3D-003250 | Sombrero de One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/sombrero-de-one-piece__BN3D-003250.jpg | https://blacknet3d.com/api/library/download/003250 (login) |
| BN3D-003205 | Goku SSJ3 |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/goku-ssj3__BN3D-003205.jpg | https://blacknet3d.com/api/library/download/003205 (login) |
| BN3D-003172 | Joker 23 cm |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/joker-23-cm__BN3D-003172.jpg | https://blacknet3d.com/api/library/download/003172 (login) |
| BN3D-003136 | As Meninas Superpoderosas — Mojo Jojo |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/as-meninas-superpoderosas-mojo-jojo__BN3D-003136.jpg | https://blacknet3d.com/api/library/download/003136 (login) |
| BN3D-003104 | Mickey Mini Flexi |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/mickey-mini-flexi__BN3D-003104.jpg | https://blacknet3d.com/api/library/download/003104 (login) |
| BN3D-003067 | Sonic Hulk |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/sonic-hulk__BN3D-003067.jpg | https://blacknet3d.com/api/library/download/003067 (login) |
| BN3D-003060 | Spider-Man Duck Noir |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/spider-man-duck-noir__BN3D-003060.jpg | https://blacknet3d.com/api/library/download/003060 (login) |
| BN3D-003059 | Homer Simpson, ángel de la muerte |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/homer-simpson-angel-de-la-muerte__BN3D-003059.jpg | https://blacknet3d.com/api/library/download/003059 (login) |
| BN3D-003035 | Cubierta para cortadora Mickey Mouse |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/cubierta-para-cortadora-mickey-mouse__BN3D-003035.jpg | https://blacknet3d.com/api/library/download/003035 (login) |
| BN3D-002993 | Llavero Minecraft |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-minecraft__BN3D-002993.jpg | https://blacknet3d.com/api/library/download/002993 (login) |
| BN3D-002991 | Llavero Naruto |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-naruto__BN3D-002991.jpg | https://blacknet3d.com/api/library/download/002991 (login) |
| BN3D-002979 | Llavero Sonic |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-sonic__BN3D-002979.jpg | https://blacknet3d.com/api/library/download/002979 (login) |
| BN3D-002978 | Llavero Spider Gwen |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-spider-gwen__BN3D-002978.jpg | https://blacknet3d.com/api/library/download/002978 (login) |
| BN3D-002977 | Llavero de SPIDERMAN |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-de-spiderman__BN3D-002977.jpg | https://blacknet3d.com/api/library/download/002977 (login) |
| BN3D-002976 | Llavero Stitch |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-stitch__BN3D-002976.jpg | https://blacknet3d.com/api/library/download/002976 (login) |
| BN3D-002947 | Goku Super Saiyajin |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/goku-super-saiyajin__BN3D-002947.jpg | https://blacknet3d.com/api/library/download/002947 (login) |
| BN3D-002933 | Caveira Jotaro |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/caveira-jotaro__BN3D-002933.jpg | https://blacknet3d.com/api/library/download/002933 (login) |
| BN3D-002929 | Cráneo de Naruto |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/craneo-de-naruto__BN3D-002929.jpg | https://blacknet3d.com/api/library/download/002929 (login) |
| BN3D-002916 | Daffy Duck Spider-Man No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/daffy-duck-spider-man-no-ams__BN3D-002916.jpg | https://blacknet3d.com/api/library/download/002916 (login) |
| BN3D-002913 | Spider-Man — Lanzador de Telarañas / Multipartes sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/spider-man-lanzador-de-telaranas-multipartes-sin-ams__BN3D-002913.jpg | https://blacknet3d.com/api/library/download/002913 (login) |
| BN3D-002912 | The Joker |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/the-joker__BN3D-002912.jpg | https://blacknet3d.com/api/library/download/002912 (login) |
| BN3D-002904 | Marco de imagen del juego arcade Space Invaders sin soportes, sin |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/marco-de-imagen-del-juego-arcade-space-invaders-sin-soportes-sin__BN3D-002904.jpg | https://blacknet3d.com/api/library/download/002904 (login) |
| BN3D-002891 | Bart Simpson |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/bart-simpson__BN3D-002891.jpg | https://blacknet3d.com/api/library/download/002891 (login) |
| BN3D-002887 | Mario The Robocop Tommy 25 cm |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/mario-the-robocop-tommy-25-cm__BN3D-002887.jpg | https://blacknet3d.com/api/library/download/002887 (login) |
| BN3D-002857 | Spiderman Stitch pijama tejido multiparts fanart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/spiderman-stitch-pijama-tejido-multiparts-fanart__BN3D-002857.jpg | https://blacknet3d.com/api/library/download/002857 (login) |
| BN3D-002855 | bagtags |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/bagtags__BN3D-002855.jpg | https://blacknet3d.com/api/library/download/002855 (login) |
| BN3D-002850 | Spider-Gwen (Serie PlaKit2) |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spider-gwen-serie-plakit2__BN3D-002850.jpg | https://blacknet3d.com/api/library/download/002850 (login) |
| BN3D-002840 | Cartucho de Nintendo Game Boy de Blastoise |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/cartucho-de-nintendo-game-boy-de-blastoise__BN3D-002840.jpg | https://blacknet3d.com/api/library/download/002840 (login) |
| BN3D-002812 | Goku SSJ3 Urbano — Figura de Anime (Sin AMS Multipartes) | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/goku-ssj3-urbano-figura-de-anime-sin-ams-multipartes__BN3D-002812.jpg | https://blacknet3d.com/api/library/download/002812 (login) |
| BN3D-002792 | Soporte para auriculares de Spiderman |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-auriculares-de-spiderman__BN3D-002792.jpg | https://blacknet3d.com/api/library/download/002792 (login) |
| BN3D-002767 | Soporte para bolígrafos de Darth Vader — Decoración de escritorio personalizada |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-boligrafos-de-darth-vader-decoracion-de-escritorio-personalizada__BN3D-002767.jpg | https://blacknet3d.com/api/library/download/002767 (login) |
| BN3D-002699 | Super Mario Bros — Tarjeta de kit Luma |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/super-mario-bros-tarjeta-de-kit-luma__BN3D-002699.jpg | https://blacknet3d.com/api/library/download/002699 (login) |
| BN3D-002688 | Pikachu de hierro (adorable Pikachu de Iron Man) No se necesita AMS |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pikachu-de-hierro-adorable-pikachu-de-iron-man-no-se-necesita-ams__BN3D-002688.jpg | https://blacknet3d.com/api/library/download/002688 (login) |
| BN3D-002597 | Pikachu X Mario No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/pikachu-x-mario-no-ams__BN3D-002597.jpg | https://blacknet3d.com/api/library/download/002597 (login) |
| BN3D-002596 | Gengar Batman sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/gengar-batman-sin-ams__BN3D-002596.jpg | https://blacknet3d.com/api/library/download/002596 (login) |
| BN3D-002588 | Mario Bros |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/mario-bros__BN3D-002588.jpg | https://blacknet3d.com/api/library/download/002588 (login) |
| BN3D-002587 | Abuelo Simpson de 15 cm |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/abuelo-simpson-de-15-cm__BN3D-002587.jpg | https://blacknet3d.com/api/library/download/002587 (login) |
| BN3D-002581 | Mickey y Minnie bebés |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/mickey-y-minnie-bebes__BN3D-002581.jpg | https://blacknet3d.com/api/library/download/002581 (login) |
| BN3D-002572 | Super Sonico |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/super-sonico__BN3D-002572.jpg | https://blacknet3d.com/api/library/download/002572 (login) |
| BN3D-002558 | Jotaro Kujo de JoJo's Bizarre Adventure |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/jotaro-kujo-de-jojo-s-bizarre-adventure__BN3D-002558.jpg | https://blacknet3d.com/api/library/download/002558 (login) |
| BN3D-002555 | Escultura de Spiderman Wicked |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/escultura-de-spiderman-wicked__BN3D-002555.jpg | https://blacknet3d.com/api/library/download/002555 (login) |
| BN3D-002547 | Stitch |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/stitch__BN3D-002547.jpg | https://blacknet3d.com/api/library/download/002547 (login) |
| BN3D-002546 | Sonic Neu |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/sonic-neu__BN3D-002546.jpg | https://blacknet3d.com/api/library/download/002546 (login) |
| BN3D-002541 | Batman sombra de murciélago fan art multiparte sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/batman-sombra-de-murcielago-fan-art-multiparte-sin-ams__BN3D-002541.jpg | https://blacknet3d.com/api/library/download/002541 (login) |
| BN3D-002538 | Sonic Flash fan art No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/sonic-flash-fan-art-no-ams__BN3D-002538.jpg | https://blacknet3d.com/api/library/download/002538 (login) |
| BN3D-002456 | Caja de luz Mundo de Nintendo |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/caja-de-luz-mundo-de-nintendo__BN3D-002456.jpg | https://blacknet3d.com/api/library/download/002456 (login) |
| BN3D-002452 | Dragon Ball Z — Lámpara de Sombra |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/dragon-ball-z-lampara-de-sombra__BN3D-002452.jpg | https://blacknet3d.com/api/library/download/002452 (login) |
| BN3D-002444 | Lámpara y punto de luz Spiderman Toon |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-y-punto-de-luz-spiderman-toon__BN3D-002444.jpg | https://blacknet3d.com/api/library/download/002444 (login) |
| BN3D-002440 | Lámpara de One Piece — Silueta Minimalista Gear 5 Nika |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-one-piece-silueta-minimalista-gear-5-nika__BN3D-002440.jpg | https://blacknet3d.com/api/library/download/002440 (login) |
| BN3D-002424 | Lámpara de One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-one-piece__BN3D-002424.jpg | https://blacknet3d.com/api/library/download/002424 (login) |
| BN3D-002407 | Spider Man |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spider-man__BN3D-002407.jpg | https://blacknet3d.com/api/library/download/002407 (login) |
| BN3D-002377 | Chibi Joker |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/chibi-joker__BN3D-002377.jpg | https://blacknet3d.com/api/library/download/002377 (login) |
| BN3D-002343 | Spider-man |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spider-man__BN3D-002343.jpg | https://blacknet3d.com/api/library/download/002343 (login) |
| BN3D-002340 | Yusuke Urameshi de Yu Yu Hakusho |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/yusuke-urameshi-de-yu-yu-hakusho__BN3D-002340.jpg | https://blacknet3d.com/api/library/download/002340 (login) |
| BN3D-002331 | Naruto Versión B |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/naruto-version-b__BN3D-002331.jpg | https://blacknet3d.com/api/library/download/002331 (login) |
| BN3D-002315 | ShadowxBatman |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/shadowxbatman__BN3D-002315.jpg | https://blacknet3d.com/api/library/download/002315 (login) |
| BN3D-002283 | Reuben (Stitch) |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/reuben-stitch__BN3D-002283.jpg | https://blacknet3d.com/api/library/download/002283 (login) |
| BN3D-002273 | Sonic el Erizo |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/sonic-el-erizo__BN3D-002273.jpg | https://blacknet3d.com/api/library/download/002273 (login) |
| BN3D-002272 | Spider-Man |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spider-man__BN3D-002272.jpg | https://blacknet3d.com/api/library/download/002272 (login) |
| BN3D-002268 | Stitch |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/stitch__BN3D-002268.jpg | https://blacknet3d.com/api/library/download/002268 (login) |
| BN3D-002265 | Superman DC |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/superman-dc__BN3D-002265.jpg | https://blacknet3d.com/api/library/download/002265 (login) |
| BN3D-002244 | Lámpara de sombra de Goku Super Saiyajin |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-sombra-de-goku-super-saiyajin__BN3D-002244.jpg | https://blacknet3d.com/api/library/download/002244 (login) |
| BN3D-002242 | Lámpara de sombra de One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-sombra-de-one-piece__BN3D-002242.jpg | https://blacknet3d.com/api/library/download/002242 (login) |
| BN3D-002233 | Caja de almacenamiento de Lego modular |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/caja-de-almacenamiento-de-lego-modular__BN3D-002233.jpg | https://blacknet3d.com/api/library/download/002233 (login) |
| BN3D-002231 | Caja-Libro Harry Potter Gryffindor |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/caja-libro-harry-potter-gryffindor__BN3D-002231.jpg | https://blacknet3d.com/api/library/download/002231 (login) |
| BN3D-002230 | Caja libro de Harry Potter Hogwarts |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/caja-libro-de-harry-potter-hogwarts__BN3D-002230.jpg | https://blacknet3d.com/api/library/download/002230 (login) |
| BN3D-002222 | One Piece — Shanks |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/one-piece-shanks__BN3D-002222.jpg | https://blacknet3d.com/api/library/download/002222 (login) |
| BN3D-002213 | Sonic Blue 45 cm |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/sonic-blue-45-cm__BN3D-002213.jpg | https://blacknet3d.com/api/library/download/002213 (login) |
| BN3D-002181 | Goku SSJ4 Daima |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/goku-ssj4-daima__BN3D-002181.jpg | https://blacknet3d.com/api/library/download/002181 (login) |
| BN3D-002170 | Maestro Roshi |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/maestro-roshi__BN3D-002170.jpg | https://blacknet3d.com/api/library/download/002170 (login) |
| BN3D-002154 | Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/batman__BN3D-002154.jpg | https://blacknet3d.com/api/library/download/002154 (login) |
| BN3D-002151 | Sonic Captain Jack Sparrow |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/sonic-captain-jack-sparrow__BN3D-002151.jpg | https://blacknet3d.com/api/library/download/002151 (login) |
| BN3D-002136 | Spider-Man |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spider-man__BN3D-002136.jpg | https://blacknet3d.com/api/library/download/002136 (login) |
| BN3D-002135 | Spider-Man traje simbionte |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spider-man-traje-simbionte__BN3D-002135.jpg | https://blacknet3d.com/api/library/download/002135 (login) |
| BN3D-002122 | Erling Haaland x Luffy Gear 5 multiparte sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/erling-haaland-x-luffy-gear-5-multiparte-sin-ams__BN3D-002122.jpg | https://blacknet3d.com/api/library/download/002122 (login) |
| BN3D-002112 | Kirby Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/kirby-mario__BN3D-002112.jpg | https://blacknet3d.com/api/library/download/002112 (login) |
| BN3D-002101 | Spider-Man bucket para pochoclos |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spider-man-bucket-para-pochoclos__BN3D-002101.jpg | https://blacknet3d.com/api/library/download/002101 (login) |
| BN3D-002093 | Gohan SSJ2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/gohan-ssj2__BN3D-002093.jpg | https://blacknet3d.com/api/library/download/002093 (login) |
| BN3D-002072 | Spider-Man Escarlata |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spider-man-escarlata__BN3D-002072.jpg | https://blacknet3d.com/api/library/download/002072 (login) |
| BN3D-002065 | Stitch — Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/stitch-chibi__BN3D-002065.jpg | https://blacknet3d.com/api/library/download/002065 (login) |
| BN3D-002054 | Mario Zelda |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mario-zelda__BN3D-002054.jpg | https://blacknet3d.com/api/library/download/002054 (login) |
| BN3D-002033 | Mickey Pearky |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mickey-pearky__BN3D-002033.jpg | https://blacknet3d.com/api/library/download/002033 (login) |
| BN3D-002013 | Shelf invader |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/shelf-invader__BN3D-002013.jpg | https://blacknet3d.com/api/library/download/002013 (login) |
| BN3D-001878 | Yarn Skein Stitch Tracker |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/yarn-skein-stitch-tracker__BN3D-001878.jpg | https://blacknet3d.com/api/library/download/001878 (login) |
| BN3D-001844 | Daffy Duck Batman Clásico |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/daffy-duck-batman-clasico__BN3D-001844.jpg | https://blacknet3d.com/api/library/download/001844 (login) |
| BN3D-001842 | Jarra chop Malvinas Argentinas 500 ml |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/jarra-chop-malvinas-argentinas-500-ml__BN3D-001842.jpg | https://blacknet3d.com/api/library/download/001842 (login) |
| BN3D-001813 | Mario Zoro |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mario-zoro__BN3D-001813.jpg | https://blacknet3d.com/api/library/download/001813 (login) |
| BN3D-001789 | Shadow X Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/shadow-x-batman__BN3D-001789.jpg | https://blacknet3d.com/api/library/download/001789 (login) |
| BN3D-001771 | Mickey |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mickey__BN3D-001771.jpg | https://blacknet3d.com/api/library/download/001771 (login) |
| BN3D-001768 | Taz y Bugs Bunny |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/taz-y-bugs-bunny__BN3D-001768.jpg | https://blacknet3d.com/api/library/download/001768 (login) |
| BN3D-001765 | Bugs Bunny |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/bugs-bunny__BN3D-001765.jpg | https://blacknet3d.com/api/library/download/001765 (login) |
| BN3D-001759 | Mario fútbol |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mario-futbol__BN3D-001759.jpg | https://blacknet3d.com/api/library/download/001759 (login) |
| BN3D-001753 | Sonic |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/sonic__BN3D-001753.jpg | https://blacknet3d.com/api/library/download/001753 (login) |
| BN3D-001750 | Batman Absolute |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/batman-absolute__BN3D-001750.jpg | https://blacknet3d.com/api/library/download/001750 (login) |
| BN3D-001748 | Batman del Futuro |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/batman-del-futuro__BN3D-001748.jpg | https://blacknet3d.com/api/library/download/001748 (login) |
| BN3D-001738 | PlaKit Dragon Ball Z Majin Buu |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/plakit-dragon-ball-z-majin-buu__BN3D-001738.jpg | https://blacknet3d.com/api/library/download/001738 (login) |
| BN3D-001701 | MarioArgentin AllParts |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/marioargentin-allparts__BN3D-001701.jpg | https://blacknet3d.com/api/library/download/001701 (login) |
| BN3D-001695 | Copa Lego |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/copa-lego__BN3D-001695.jpg | https://blacknet3d.com/api/library/download/001695 (login) |
| BN3D-001691 | Mario Capitán América Tommy 25 cm |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mario-capitan-america-tommy-25-cm__BN3D-001691.jpg | https://blacknet3d.com/api/library/download/001691 (login) |
| BN3D-001690 | Luffy One Piece Gear 5 multicolor No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/luffy-one-piece-gear-5-multicolor-no-ams__BN3D-001690.jpg | https://blacknet3d.com/api/library/download/001690 (login) |
| BN3D-001668 | Stitch sentado multipiezas | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/stitch-sentado-multipiezas__BN3D-001668.jpg | https://blacknet3d.com/api/library/download/001668 (login) |
| BN3D-001655 | Spiderman fan art multicolor | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/spiderman-fan-art-multicolor__BN3D-001655.jpg | https://blacknet3d.com/api/library/download/001655 (login) |
| BN3D-001651 | Spiderman vs Venom |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spiderman-vs-venom__BN3D-001651.jpg | https://blacknet3d.com/api/library/download/001651 (login) |
| BN3D-001637 | Harry Potter caja para anillo Golden Snitch con cierre magnético |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/harry-potter-caja-para-anillo-golden-snitch-con-cierre-magnetico__BN3D-001637.jpg | https://blacknet3d.com/api/library/download/001637 (login) |
| BN3D-001636 | Set de Harry Potter |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/set-de-harry-potter__BN3D-001636.jpg | https://blacknet3d.com/api/library/download/001636 (login) |
| BN3D-001612 | Harry Potter Ford Anglia Voladora |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/harry-potter-ford-anglia-voladora__BN3D-001612.jpg | https://blacknet3d.com/api/library/download/001612 (login) |
| BN3D-001610 | Adorno de Harry Potter |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/adorno-de-harry-potter__BN3D-001610.jpg | https://blacknet3d.com/api/library/download/001610 (login) |
| BN3D-001550 | Luffy fan art urbana No AMS multiparts de One Piece | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/luffy-fan-art-urbana-no-ams-multiparts-de-one-piece__BN3D-001550.jpg | https://blacknet3d.com/api/library/download/001550 (login) |
| BN3D-001514 | Baba Chops |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/baba-chops__BN3D-001514.jpg | https://blacknet3d.com/api/library/download/001514 (login) |
| BN3D-001490 | Sammyni Spiderini |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/sammyni-spiderini__BN3D-001490.jpg | https://blacknet3d.com/api/library/download/001490 (login) |
| BN3D-001471 | Batman AK |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/batman-ak__BN3D-001471.jpg | https://blacknet3d.com/api/library/download/001471 (login) |
| BN3D-001454 | Base de evolución de Gastly para Nintendo Switch 2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/base-de-evolucion-de-gastly-para-nintendo-switch-2__BN3D-001454.jpg | https://blacknet3d.com/api/library/download/001454 (login) |
| BN3D-001431 | Mario Bros Fútbol V2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mario-bros-futbol-v2__BN3D-001431.jpg | https://blacknet3d.com/api/library/download/001431 (login) |
| BN3D-001420 | Joker Heath Ledger Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/joker-heath-ledger-chibi__BN3D-001420.jpg | https://blacknet3d.com/api/library/download/001420 (login) |
| BN3D-001384 | Joker Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/joker-chibi__BN3D-001384.jpg | https://blacknet3d.com/api/library/download/001384 (login) |
| BN3D-001360 | Spider-Man venomatizado |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spider-man-venomatizado__BN3D-001360.jpg | https://blacknet3d.com/api/library/download/001360 (login) |
| BN3D-001357 | Supersonic sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/supersonic-sin-ams__BN3D-001357.jpg | https://blacknet3d.com/api/library/download/001357 (login) |
| BN3D-001348 | Mickey Mouse hechicero |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mickey-mouse-hechicero__BN3D-001348.jpg | https://blacknet3d.com/api/library/download/001348 (login) |
| BN3D-001325 | Joker multipart escala 100% | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/joker-multipart-escala-100__BN3D-001325.jpg | https://blacknet3d.com/api/library/download/001325 (login) |
| BN3D-001324 | Joker tejido |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/joker-tejido__BN3D-001324.jpg | https://blacknet3d.com/api/library/download/001324 (login) |
| BN3D-001307 | Spiderman Multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/spiderman-multipart__BN3D-001307.jpg | https://blacknet3d.com/api/library/download/001307 (login) |
| BN3D-001299 | Spider-Man tejido multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/spider-man-tejido-multipartes__BN3D-001299.jpg | https://blacknet3d.com/api/library/download/001299 (login) |
| BN3D-001284 | Sonic Multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/sonic-multipart__BN3D-001284.jpg | https://blacknet3d.com/api/library/download/001284 (login) |
| BN3D-001255 | Mickey llavero tejido |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mickey-llavero-tejido__BN3D-001255.jpg | https://blacknet3d.com/api/library/download/001255 (login) |
| BN3D-001253 | Sonic tejido multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/sonic-tejido-multipartes__BN3D-001253.jpg | https://blacknet3d.com/api/library/download/001253 (login) |
| BN3D-001233 | Kid Buu Multipart de tamaño pequeño | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/kid-buu-multipart-de-tamano-pequeno__BN3D-001233.jpg | https://blacknet3d.com/api/library/download/001233 (login) |
| BN3D-001231 | Pikachu Wolverine |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-wolverine__BN3D-001231.jpg | https://blacknet3d.com/api/library/download/001231 (login) |
| BN3D-001225 | Naruto Multipart Gran Tamaño 100% | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/naruto-multipart-gran-tamano-100__BN3D-001225.jpg | https://blacknet3d.com/api/library/download/001225 (login) |
| BN3D-001223 | Goku tejido multicolor | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/goku-tejido-multicolor__BN3D-001223.jpg | https://blacknet3d.com/api/library/download/001223 (login) |
| BN3D-001215 | Vegeta tejido en piezas |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/vegeta-tejido-en-piezas__BN3D-001215.jpg | https://blacknet3d.com/api/library/download/001215 (login) |
| BN3D-001202 | Spiderbot |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spiderbot__BN3D-001202.jpg | https://blacknet3d.com/api/library/download/001202 (login) |
| BN3D-001138 | Radar Dragon Ball de 11 cm |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/radar-dragon-ball-de-11-cm__BN3D-001138.jpg | https://blacknet3d.com/api/library/download/001138 (login) |
| BN3D-001076 | Bugs Bunny |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/bugs-bunny__BN3D-001076.jpg | https://blacknet3d.com/api/library/download/001076 (login) |
| BN3D-001048 | Super Simpson |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/super-simpson__BN3D-001048.jpg | https://blacknet3d.com/api/library/download/001048 (login) |
| BN3D-001045 | Manija Chop |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/manija-chop__BN3D-001045.jpg | https://blacknet3d.com/api/library/download/001045 (login) |
| BN3D-000994 | Casco Batman Stormtrooper |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/casco-batman-stormtrooper__BN3D-000994.jpg | https://blacknet3d.com/api/library/download/000994 (login) |
| BN3D-000993 | Máscara de Sonic Movie |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-de-sonic-movie__BN3D-000993.jpg | https://blacknet3d.com/api/library/download/000993 (login) |
| BN3D-000991 | Máscara de Stitch |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-de-stitch__BN3D-000991.jpg | https://blacknet3d.com/api/library/download/000991 (login) |

### pokemon (358)

#### Not commercialisable: protected brand (358)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004096 | Pikachu |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/pikachu__BN3D-004096.jpg | https://blacknet3d.com/api/library/download/004096 (login) |
| BN3D-004094 | Squirtle |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/squirtle__BN3D-004094.jpg | https://blacknet3d.com/api/library/download/004094 (login) |
| BN3D-004093 | Psyduck – edición cabeza de Pokébola |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/psyduck-edicion-cabeza-de-pokebola__BN3D-004093.jpg | https://blacknet3d.com/api/library/download/004093 (login) |
| BN3D-004092 | Clefairy – Pokébola Headshot Edition |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/clefairy-pokebola-headshot-edition__BN3D-004092.jpg | https://blacknet3d.com/api/library/download/004092 (login) |
| BN3D-004091 | Eevee |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/eevee__BN3D-004091.jpg | https://blacknet3d.com/api/library/download/004091 (login) |
| BN3D-004089 | Soporte para pañuelos Pokémon Togepi |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-panuelos-pokemon-togepi__BN3D-004089.jpg | https://blacknet3d.com/api/library/download/004089 (login) |
| BN3D-004021 | Estatua de Pikachu Mago |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/estatua-de-pikachu-mago__BN3D-004021.jpg | https://blacknet3d.com/api/library/download/004021 (login) |
| BN3D-004012 | Pikachu Oggie Boogie Poncho |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/pikachu-oggie-boogie-poncho__BN3D-004012.jpg | https://blacknet3d.com/api/library/download/004012 (login) |
| BN3D-004009 | Soporte para teléfono de Bulbasaur |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-telefono-de-bulbasaur__BN3D-004009.jpg | https://blacknet3d.com/api/library/download/004009 (login) |
| BN3D-003912 | Charmander Calabaza |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/charmander-calabaza__BN3D-003912.jpg | https://blacknet3d.com/api/library/download/003912 (login) |
| BN3D-003766 | Eevee v2 No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/eevee-v2-no-ams__BN3D-003766.jpg | https://blacknet3d.com/api/library/download/003766 (login) |
| BN3D-003763 | Charmander No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/charmander-no-ams__BN3D-003763.jpg | https://blacknet3d.com/api/library/download/003763 (login) |
| BN3D-003762 | Squirtle V2 No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/squirtle-v2-no-ams__BN3D-003762.jpg | https://blacknet3d.com/api/library/download/003762 (login) |
| BN3D-003760 | Snorlax v2 No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/snorlax-v2-no-ams__BN3D-003760.jpg | https://blacknet3d.com/api/library/download/003760 (login) |
| BN3D-003758 | Eevee No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/eevee-no-ams__BN3D-003758.jpg | https://blacknet3d.com/api/library/download/003758 (login) |
| BN3D-003757 | Gengar No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/gengar-no-ams__BN3D-003757.jpg | https://blacknet3d.com/api/library/download/003757 (login) |
| BN3D-003756 | Pikachu v2 No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/pikachu-v2-no-ams__BN3D-003756.jpg | https://blacknet3d.com/api/library/download/003756 (login) |
| BN3D-003755 | Bulbasaur No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/bulbasaur-no-ams__BN3D-003755.jpg | https://blacknet3d.com/api/library/download/003755 (login) |
| BN3D-003644 | Soporte para auriculares de Snorlax |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-auriculares-de-snorlax__BN3D-003644.jpg | https://blacknet3d.com/api/library/download/003644 (login) |
| BN3D-003642 | Soporte para control Bulbasaur |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-control-bulbasaur__BN3D-003642.jpg | https://blacknet3d.com/api/library/download/003642 (login) |
| BN3D-003636 | Soporte para brazo de Charizard |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-brazo-de-charizard__BN3D-003636.jpg | https://blacknet3d.com/api/library/download/003636 (login) |
| BN3D-003631 | Pokébola Haunter Magsafe |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/pokebola-haunter-magsafe__BN3D-003631.jpg | https://blacknet3d.com/api/library/download/003631 (login) |
| BN3D-003629 | Grookey Pokébola MagSafe |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/grookey-pokebola-magsafe__BN3D-003629.jpg | https://blacknet3d.com/api/library/download/003629 (login) |
| BN3D-003625 | Soporte para joystick de Lucario |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-joystick-de-lucario__BN3D-003625.jpg | https://blacknet3d.com/api/library/download/003625 (login) |
| BN3D-003593 | Misty de Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/misty-de-pokemon__BN3D-003593.jpg | https://blacknet3d.com/api/library/download/003593 (login) |
| BN3D-003533 | Modelos Pokémon con estilo Warhammer: Charmander, Cubone, Dreadnought, Lucario, Pikachu, Squirtle y Blastoise |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/modelos-pokemon-con-estilo-warhammer-charmander-cubone-dreadnought-lucario-pikachu-squirtle-y-blastoise__BN3D-003533.jpg | https://blacknet3d.com/api/library/download/003533 (login) |
| BN3D-003481 | Snorlax x Majin Boo: El guardián de los dulces |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/snorlax-x-majin-boo-el-guardian-de-los-dulces__BN3D-003481.jpg | https://blacknet3d.com/api/library/download/003481 (login) |
| BN3D-003378 | Psyduck |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/psyduck__BN3D-003378.jpg | https://blacknet3d.com/api/library/download/003378 (login) |
| BN3D-003377 | Misty de Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/misty-de-pokemon__BN3D-003377.jpg | https://blacknet3d.com/api/library/download/003377 (login) |
| BN3D-003376 | Brock de Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/brock-de-pokemon__BN3D-003376.jpg | https://blacknet3d.com/api/library/download/003376 (login) |
| BN3D-003375 | Pokémon Ash Ketchum (Satoshi) |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/pokemon-ash-ketchum-satoshi__BN3D-003375.jpg | https://blacknet3d.com/api/library/download/003375 (login) |
| BN3D-003369 | Chibi Mewtwo |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/chibi-mewtwo__BN3D-003369.jpg | https://blacknet3d.com/api/library/download/003369 (login) |
| BN3D-003368 | Squirtle chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/squirtle-chibi__BN3D-003368.jpg | https://blacknet3d.com/api/library/download/003368 (login) |
| BN3D-003366 | Charmander evolución |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/charmander-evolucion__BN3D-003366.jpg | https://blacknet3d.com/api/library/download/003366 (login) |
| BN3D-003261 | Snorlax Final |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/snorlax-final__BN3D-003261.jpg | https://blacknet3d.com/api/library/download/003261 (login) |
| BN3D-003115 | Pikachu |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/pikachu__BN3D-003115.jpg | https://blacknet3d.com/api/library/download/003115 (login) |
| BN3D-003103 | Mewtwo |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/mewtwo__BN3D-003103.jpg | https://blacknet3d.com/api/library/download/003103 (login) |
| BN3D-003088 | Charmander |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/charmander__BN3D-003088.jpg | https://blacknet3d.com/api/library/download/003088 (login) |
| BN3D-003087 | Charizard |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/charizard__BN3D-003087.jpg | https://blacknet3d.com/api/library/download/003087 (login) |
| BN3D-003021 | Juego de equilibrio Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/juego-de-equilibrio-pokemon__BN3D-003021.jpg | https://blacknet3d.com/api/library/download/003021 (login) |
| BN3D-002985 | Llavero Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-pokemon__BN3D-002985.jpg | https://blacknet3d.com/api/library/download/002985 (login) |
| BN3D-002923 | Charizard (Mega Charizard Y) |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/charizard-mega-charizard-y__BN3D-002923.jpg | https://blacknet3d.com/api/library/download/002923 (login) |
| BN3D-002922 | Entei Pokémon multicolorido multipartes sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/entei-pokemon-multicolorido-multipartes-sin-ams__BN3D-002922.jpg | https://blacknet3d.com/api/library/download/002922 (login) |
| BN3D-002898 | Charmander Toothless pijama fanart |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/charmander-toothless-pijama-fanart__BN3D-002898.jpg | https://blacknet3d.com/api/library/download/002898 (login) |
| BN3D-002844 | Rayquaza TCG carta en relieve |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/rayquaza-tcg-carta-en-relieve__BN3D-002844.jpg | https://blacknet3d.com/api/library/download/002844 (login) |
| BN3D-002843 | Carta de Alivio Mewtwo TCG |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/carta-de-alivio-mewtwo-tcg__BN3D-002843.jpg | https://blacknet3d.com/api/library/download/002843 (login) |
| BN3D-002842 | Cartucho de Gengar para Nintendo Game Boy |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/cartucho-de-gengar-para-nintendo-game-boy__BN3D-002842.jpg | https://blacknet3d.com/api/library/download/002842 (login) |
| BN3D-002841 | Cartucho de Game Boy Charizard |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/cartucho-de-game-boy-charizard__BN3D-002841.jpg | https://blacknet3d.com/api/library/download/002841 (login) |
| BN3D-002839 | Pikachu – Relieve TCG |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pikachu-relieve-tcg__BN3D-002839.jpg | https://blacknet3d.com/api/library/download/002839 (login) |
| BN3D-002838 | Carta en relieve Gengar TCG |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/carta-en-relieve-gengar-tcg__BN3D-002838.jpg | https://blacknet3d.com/api/library/download/002838 (login) |
| BN3D-002824 | Charmander y Charizard caja de luz — lámpara Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/charmander-y-charizard-caja-de-luz-lampara-pokemon__BN3D-002824.jpg | https://blacknet3d.com/api/library/download/002824 (login) |
| BN3D-002809 | Snorlax Chibi — Impresión multicolor de piezas desmontables (no requiere AMS, no requiere soportes) | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/snorlax-chibi-impresion-multicolor-de-piezas-desmontables-no-requiere-ams-no-requiere-soportes__BN3D-002809.jpg | https://blacknet3d.com/api/library/download/002809 (login) |
| BN3D-002797 | Pokéball Fidget Giratorio |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokeball-fidget-giratorio__BN3D-002797.jpg | https://blacknet3d.com/api/library/download/002797 (login) |
| BN3D-002795 | Bulbasaur de alta calidad 15 cm multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/bulbasaur-de-alta-calidad-15-cm-multipartes__BN3D-002795.jpg | https://blacknet3d.com/api/library/download/002795 (login) |
| BN3D-002737 | Pokémon #151 — Tarjeta de kit Mew |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-151-tarjeta-de-kit-mew__BN3D-002737.jpg | https://blacknet3d.com/api/library/download/002737 (login) |
| BN3D-002736 | Tarjeta de kit de Bulbasaur |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/tarjeta-de-kit-de-bulbasaur__BN3D-002736.jpg | https://blacknet3d.com/api/library/download/002736 (login) |
| BN3D-002735 | Pokémon #056 — Mankey tarjeta kit |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-056-mankey-tarjeta-kit__BN3D-002735.jpg | https://blacknet3d.com/api/library/download/002735 (login) |
| BN3D-002734 | Tarjeta de kit de Pokémon #214 — Heracross |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/tarjeta-de-kit-de-pokemon-214-heracross__BN3D-002734.jpg | https://blacknet3d.com/api/library/download/002734 (login) |
| BN3D-002733 | Pokémon #438 — Tarjeta de kit de Bonsly |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-438-tarjeta-de-kit-de-bonsly__BN3D-002733.jpg | https://blacknet3d.com/api/library/download/002733 (login) |
| BN3D-002732 | Tarjeta kit de Gengar |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/tarjeta-kit-de-gengar__BN3D-002732.jpg | https://blacknet3d.com/api/library/download/002732 (login) |
| BN3D-002731 | Pokémon #104 — Tarjeta kit de Cubone |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-104-tarjeta-kit-de-cubone__BN3D-002731.jpg | https://blacknet3d.com/api/library/download/002731 (login) |
| BN3D-002730 | Pokémon #062 Poliwrath tarjeta de kit |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-062-poliwrath-tarjeta-de-kit__BN3D-002730.jpg | https://blacknet3d.com/api/library/download/002730 (login) |
| BN3D-002729 | Pokémon #058 — Tarjeta de kit de Growlithe |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-058-tarjeta-de-kit-de-growlithe__BN3D-002729.jpg | https://blacknet3d.com/api/library/download/002729 (login) |
| BN3D-002728 | Tarjeta de kit de Pichu |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/tarjeta-de-kit-de-pichu__BN3D-002728.jpg | https://blacknet3d.com/api/library/download/002728 (login) |
| BN3D-002727 | Pokémon #0133 — Eevee tarjeta de kit |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-0133-eevee-tarjeta-de-kit__BN3D-002727.jpg | https://blacknet3d.com/api/library/download/002727 (login) |
| BN3D-002726 | Pokémon #129 — Tarjeta de kit de Magikarp |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-129-tarjeta-de-kit-de-magikarp__BN3D-002726.jpg | https://blacknet3d.com/api/library/download/002726 (login) |
| BN3D-002724 | Pokémon #155 — Cyndaquil |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-155-cyndaquil__BN3D-002724.jpg | https://blacknet3d.com/api/library/download/002724 (login) |
| BN3D-002723 | Pokémon #043 Oddish tarjeta kit |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-043-oddish-tarjeta-kit__BN3D-002723.jpg | https://blacknet3d.com/api/library/download/002723 (login) |
| BN3D-002722 | Pokémon #194 — Tarjeta de kit de Wooper |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-194-tarjeta-de-kit-de-wooper__BN3D-002722.jpg | https://blacknet3d.com/api/library/download/002722 (login) |
| BN3D-002721 | Pokémon #123 — Scyther Tarjeta kit |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-123-scyther-tarjeta-kit__BN3D-002721.jpg | https://blacknet3d.com/api/library/download/002721 (login) |
| BN3D-002720 | Pokémon #183 — Marill |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-183-marill__BN3D-002720.jpg | https://blacknet3d.com/api/library/download/002720 (login) |
| BN3D-002718 | Pokémon #098 Krabby tarjeta de kit |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-098-krabby-tarjeta-de-kit__BN3D-002718.jpg | https://blacknet3d.com/api/library/download/002718 (login) |
| BN3D-002717 | Tarjeta de kit de Pikachu |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/tarjeta-de-kit-de-pikachu__BN3D-002717.jpg | https://blacknet3d.com/api/library/download/002717 (login) |
| BN3D-002716 | Tarjeta de kit de Umbreon |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/tarjeta-de-kit-de-umbreon__BN3D-002716.jpg | https://blacknet3d.com/api/library/download/002716 (login) |
| BN3D-002715 | Pokemon #074 — Geodude tarjeta kit |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-074-geodude-tarjeta-kit__BN3D-002715.jpg | https://blacknet3d.com/api/library/download/002715 (login) |
| BN3D-002714 | Pokemon #052 — Meowth Tarjeta de kit |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-052-meowth-tarjeta-de-kit__BN3D-002714.jpg | https://blacknet3d.com/api/library/download/002714 (login) |
| BN3D-002713 | Pokémon #004 — Tarjeta de kit de Charmander |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-004-tarjeta-de-kit-de-charmander__BN3D-002713.jpg | https://blacknet3d.com/api/library/download/002713 (login) |
| BN3D-002712 | Pokémon #039 — Jigglypuff tarjeta de kit |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-039-jigglypuff-tarjeta-de-kit__BN3D-002712.jpg | https://blacknet3d.com/api/library/download/002712 (login) |
| BN3D-002711 | Pokémon #212 — Tarjeta de kit Scizor |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-212-tarjeta-de-kit-scizor__BN3D-002711.jpg | https://blacknet3d.com/api/library/download/002711 (login) |
| BN3D-002710 | Pokémon #158 — Tarjeta de kit de Totodile |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-158-tarjeta-de-kit-de-totodile__BN3D-002710.jpg | https://blacknet3d.com/api/library/download/002710 (login) |
| BN3D-002709 | Pokémon #012 Butterfree tarjeta de kit |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-012-butterfree-tarjeta-de-kit__BN3D-002709.jpg | https://blacknet3d.com/api/library/download/002709 (login) |
| BN3D-002708 | Pokémon #127 — Pinsir tarjeta de kit |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-127-pinsir-tarjeta-de-kit__BN3D-002708.jpg | https://blacknet3d.com/api/library/download/002708 (login) |
| BN3D-002707 | Pokémon #163 — Tarjeta de kit de Hoot Hoot |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-163-tarjeta-de-kit-de-hoot-hoot__BN3D-002707.jpg | https://blacknet3d.com/api/library/download/002707 (login) |
| BN3D-002706 | Pokémon #131 — Tarjeta de kit de Lapras |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-131-tarjeta-de-kit-de-lapras__BN3D-002706.jpg | https://blacknet3d.com/api/library/download/002706 (login) |
| BN3D-002704 | Pokémon #007 — Tarjeta de kit de Squirtle |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-007-tarjeta-de-kit-de-squirtle__BN3D-002704.jpg | https://blacknet3d.com/api/library/download/002704 (login) |
| BN3D-002703 | Pokémon #048 — Venonat tarjeta de kit |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-048-venonat-tarjeta-de-kit__BN3D-002703.jpg | https://blacknet3d.com/api/library/download/002703 (login) |
| BN3D-002702 | Pokémon #448 — Tarjeta de kit de Lucario |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-448-tarjeta-de-kit-de-lucario__BN3D-002702.jpg | https://blacknet3d.com/api/library/download/002702 (login) |
| BN3D-002701 | Tarjeta de kit de Psyduck |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/tarjeta-de-kit-de-psyduck__BN3D-002701.jpg | https://blacknet3d.com/api/library/download/002701 (login) |
| BN3D-002700 | Pokémon #040 — Tarjeta de kit de Wigglytuff |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-040-tarjeta-de-kit-de-wigglytuff__BN3D-002700.jpg | https://blacknet3d.com/api/library/download/002700 (login) |
| BN3D-002698 | Pokémon #196 — Tarjeta Kit de Espeon |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-196-tarjeta-kit-de-espeon__BN3D-002698.jpg | https://blacknet3d.com/api/library/download/002698 (login) |
| BN3D-002697 | Pokémon #216 Teddiursa |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-216-teddiursa__BN3D-002697.jpg | https://blacknet3d.com/api/library/download/002697 (login) |
| BN3D-002696 | Tarjeta de kit de Tentacool Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/tarjeta-de-kit-de-tentacool-pokemon__BN3D-002696.jpg | https://blacknet3d.com/api/library/download/002696 (login) |
| BN3D-002695 | Pokémon #006 — Tarjeta de kit de Charizard |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-006-tarjeta-de-kit-de-charizard__BN3D-002695.jpg | https://blacknet3d.com/api/library/download/002695 (login) |
| BN3D-002694 | Pokémon #143 — Tarjeta kit Snorlax |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-143-tarjeta-kit-snorlax__BN3D-002694.jpg | https://blacknet3d.com/api/library/download/002694 (login) |
| BN3D-002693 | Pokémon #246 — Tarjeta de Kit de Larvitar |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-246-tarjeta-de-kit-de-larvitar__BN3D-002693.jpg | https://blacknet3d.com/api/library/download/002693 (login) |
| BN3D-002692 | Pokémon #179 — Tarjeta kit Mareep |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-179-tarjeta-kit-mareep__BN3D-002692.jpg | https://blacknet3d.com/api/library/download/002692 (login) |
| BN3D-002691 | Pokémon #213 — Tarjeta de kit de Shuckle |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-213-tarjeta-de-kit-de-shuckle__BN3D-002691.jpg | https://blacknet3d.com/api/library/download/002691 (login) |
| BN3D-002690 | Dr Strange — Pikachu Sin AMS (Multipartes) | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/dr-strange-pikachu-sin-ams-multipartes__BN3D-002690.jpg | https://blacknet3d.com/api/library/download/002690 (login) |
| BN3D-002689 | Lindo Thor Pikachu No se necesita AMS |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lindo-thor-pikachu-no-se-necesita-ams__BN3D-002689.jpg | https://blacknet3d.com/api/library/download/002689 (login) |
| BN3D-002684 | Ant Man — Pikachu Sin AMS (Multipiezas) | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/ant-man-pikachu-sin-ams-multipiezas__BN3D-002684.jpg | https://blacknet3d.com/api/library/download/002684 (login) |
| BN3D-002683 | Pikachu — Venom sin AMS (Varias piezas) | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/pikachu-venom-sin-ams-varias-piezas__BN3D-002683.jpg | https://blacknet3d.com/api/library/download/002683 (login) |
| BN3D-002681 | Llavero de Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/llavero-de-pokemon__BN3D-002681.jpg | https://blacknet3d.com/api/library/download/002681 (login) |
| BN3D-002599 | Pikachu Stitch crochet sin AMS fan art multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/pikachu-stitch-crochet-sin-ams-fan-art-multiparts__BN3D-002599.jpg | https://blacknet3d.com/api/library/download/002599 (login) |
| BN3D-002550 | Carta de Squirtle |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/carta-de-squirtle__BN3D-002550.jpg | https://blacknet3d.com/api/library/download/002550 (login) |
| BN3D-002478 | Pokémon — Clickers Fidget |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-clickers-fidget__BN3D-002478.jpg | https://blacknet3d.com/api/library/download/002478 (login) |
| BN3D-002477 | Clickers fidget 5 de Pokémon: Haunter, Ditto y más |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/clickers-fidget-5-de-pokemon-haunter-ditto-y-mas__BN3D-002477.jpg | https://blacknet3d.com/api/library/download/002477 (login) |
| BN3D-002476 | Pokémon — Pikachu Clicadores de Humor |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-pikachu-clicadores-de-humor__BN3D-002476.jpg | https://blacknet3d.com/api/library/download/002476 (login) |
| BN3D-002422 | Pokémon — Clickers Fidget 2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-clickers-fidget-2__BN3D-002422.jpg | https://blacknet3d.com/api/library/download/002422 (login) |
| BN3D-002399 | Pikachu Fairy |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pikachu-fairy__BN3D-002399.jpg | https://blacknet3d.com/api/library/download/002399 (login) |
| BN3D-002357 | Lugia hembra fan art de Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lugia-hembra-fan-art-de-pokemon__BN3D-002357.jpg | https://blacknet3d.com/api/library/download/002357 (login) |
| BN3D-002336 | Stitch Pikachu Crochet |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/stitch-pikachu-crochet__BN3D-002336.jpg | https://blacknet3d.com/api/library/download/002336 (login) |
| BN3D-002297 | Pikachu de edición navideña |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pikachu-de-edicion-navidena__BN3D-002297.jpg | https://blacknet3d.com/api/library/download/002297 (login) |
| BN3D-002295 | Pikachu |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pikachu__BN3D-002295.jpg | https://blacknet3d.com/api/library/download/002295 (login) |
| BN3D-002288 | Pokémon Charizard |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-charizard__BN3D-002288.jpg | https://blacknet3d.com/api/library/download/002288 (login) |
| BN3D-002287 | Pokémon Sylveon |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pokemon-sylveon__BN3D-002287.jpg | https://blacknet3d.com/api/library/download/002287 (login) |
| BN3D-002258 | Umbreon |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/umbreon__BN3D-002258.jpg | https://blacknet3d.com/api/library/download/002258 (login) |
| BN3D-002237 | Lámpara LED de calabaza de Halloween de Gengar |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-led-de-calabaza-de-halloween-de-gengar__BN3D-002237.jpg | https://blacknet3d.com/api/library/download/002237 (login) |
| BN3D-002148 | Carta 3D para impresora Charmander |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/carta-3d-para-impresora-charmander__BN3D-002148.jpg | https://blacknet3d.com/api/library/download/002148 (login) |
| BN3D-002134 | Bulbasaur Stitch Crochet |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/bulbasaur-stitch-crochet__BN3D-002134.jpg | https://blacknet3d.com/api/library/download/002134 (login) |
| BN3D-002083 | Pikachu Pixel |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-pixel__BN3D-002083.jpg | https://blacknet3d.com/api/library/download/002083 (login) |
| BN3D-001778 | Eevee DS |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/eevee-ds__BN3D-001778.jpg | https://blacknet3d.com/api/library/download/001778 (login) |
| BN3D-001740 | Delivery charizard para el hogar |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/delivery-charizard-para-el-hogar__BN3D-001740.jpg | https://blacknet3d.com/api/library/download/001740 (login) |
| BN3D-001737 | Soporte para control de Charizard Azul |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-control-de-charizard-azul__BN3D-001737.jpg | https://blacknet3d.com/api/library/download/001737 (login) |
| BN3D-001672 | Porta lapiceros Bulbasaur |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/porta-lapiceros-bulbasaur__BN3D-001672.jpg | https://blacknet3d.com/api/library/download/001672 (login) |
| BN3D-001646 | Umbreon para ventana |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/umbreon-para-ventana__BN3D-001646.jpg | https://blacknet3d.com/api/library/download/001646 (login) |
| BN3D-001596 | Gengar |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/gengar__BN3D-001596.jpg | https://blacknet3d.com/api/library/download/001596 (login) |
| BN3D-001593 | Charmander |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/charmander__BN3D-001593.jpg | https://blacknet3d.com/api/library/download/001593 (login) |
| BN3D-001592 | Bulbasaur |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/bulbasaur__BN3D-001592.jpg | https://blacknet3d.com/api/library/download/001592 (login) |
| BN3D-001565 | Mewtwo |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mewtwo__BN3D-001565.jpg | https://blacknet3d.com/api/library/download/001565 (login) |
| BN3D-001469 | Estatua de Umbreon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/estatua-de-umbreon__BN3D-001469.jpg | https://blacknet3d.com/api/library/download/001469 (login) |
| BN3D-001468 | Squirtle de tamaño real |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/squirtle-de-tamano-real__BN3D-001468.jpg | https://blacknet3d.com/api/library/download/001468 (login) |
| BN3D-001467 | Jigglypuff de tamaño real |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/jigglypuff-de-tamano-real__BN3D-001467.jpg | https://blacknet3d.com/api/library/download/001467 (login) |
| BN3D-001466 | Eevee tamaño real |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/eevee-tamano-real__BN3D-001466.jpg | https://blacknet3d.com/api/library/download/001466 (login) |
| BN3D-001463 | Compañero de pantalla de Pikachu |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/companero-de-pantalla-de-pikachu__BN3D-001463.jpg | https://blacknet3d.com/api/library/download/001463 (login) |
| BN3D-001459 | Mimikyu Pikachu |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mimikyu-pikachu__BN3D-001459.jpg | https://blacknet3d.com/api/library/download/001459 (login) |
| BN3D-001345 | Poncho de Pikachu y Magikarp |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/poncho-de-pikachu-y-magikarp__BN3D-001345.jpg | https://blacknet3d.com/api/library/download/001345 (login) |
| BN3D-001330 | Psyduck tejido multipart 50% escala | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/psyduck-tejido-multipart-50-escala__BN3D-001330.jpg | https://blacknet3d.com/api/library/download/001330 (login) |
| BN3D-001317 | Caterpie llavero y multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/caterpie-llavero-y-multipart__BN3D-001317.jpg | https://blacknet3d.com/api/library/download/001317 (login) |
| BN3D-001286 | Squirtle tejido multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/squirtle-tejido-multipart__BN3D-001286.jpg | https://blacknet3d.com/api/library/download/001286 (login) |
| BN3D-001283 | Chikorita tejido multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/chikorita-tejido-multipart__BN3D-001283.jpg | https://blacknet3d.com/api/library/download/001283 (login) |
| BN3D-001269 | Snorlax tejido multicolor | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/snorlax-tejido-multicolor__BN3D-001269.jpg | https://blacknet3d.com/api/library/download/001269 (login) |
| BN3D-001264 | Pikachu tejido multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-tejido-multipart__BN3D-001264.jpg | https://blacknet3d.com/api/library/download/001264 (login) |
| BN3D-001254 | Charmander tejido multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/charmander-tejido-multipartes__BN3D-001254.jpg | https://blacknet3d.com/api/library/download/001254 (login) |
| BN3D-001246 | Bulbasaur tejido |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/bulbasaur-tejido__BN3D-001246.jpg | https://blacknet3d.com/api/library/download/001246 (login) |
| BN3D-001244 | Pokemon Wartortle |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pokemon-wartortle__BN3D-001244.jpg | https://blacknet3d.com/api/library/download/001244 (login) |
| BN3D-001232 | Leroy Knitted Multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/leroy-knitted-multipart__BN3D-001232.jpg | https://blacknet3d.com/api/library/download/001232 (login) |
| BN3D-001228 | Bulbasaur Urban Vibes Multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/bulbasaur-urban-vibes-multipart__BN3D-001228.jpg | https://blacknet3d.com/api/library/download/001228 (login) |
| BN3D-001221 | Eevee tejido multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/eevee-tejido-multipart__BN3D-001221.jpg | https://blacknet3d.com/api/library/download/001221 (login) |
| BN3D-001127 | Pikachu femenino estilo Stitch crochet |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-femenino-estilo-stitch-crochet__BN3D-001127.jpg | https://blacknet3d.com/api/library/download/001127 (login) |
| BN3D-001126 | Llaveros de inicio de Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llaveros-de-inicio-de-pokemon__BN3D-001126.jpg | https://blacknet3d.com/api/library/download/001126 (login) |
| BN3D-000577 | Pikachu Cosplay |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000577.jpg | https://blacknet3d.com/api/library/download/000577 (login) |
| BN3D-000576 | Pikachu disfrazado de Chikorita — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000576.jpg | https://blacknet3d.com/api/library/download/000576 (login) |
| BN3D-000575 | Pikachu Cosplay |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000575.jpg | https://blacknet3d.com/api/library/download/000575 (login) |
| BN3D-000574 | Pikachu Charmander |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-charmander__BN3D-000574.jpg | https://blacknet3d.com/api/library/download/000574 (login) |
| BN3D-000573 | Pikachu cosplay Charizard X — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-charizard__BN3D-000573.jpg | https://blacknet3d.com/api/library/download/000573 (login) |
| BN3D-000572 | Pikachu disfrazado de Butterfree — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-butterfree__BN3D-000572.jpg | https://blacknet3d.com/api/library/download/000572 (login) |
| BN3D-000571 | Pikachu disfrazado de Bulbasaur — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000571.jpg | https://blacknet3d.com/api/library/download/000571 (login) |
| BN3D-000570 | Pikachu disfrazado de Beedrill — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-beedrill__BN3D-000570.jpg | https://blacknet3d.com/api/library/download/000570 (login) |
| BN3D-000569 | Pikachu disfrazado de Abra — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000569.jpg | https://blacknet3d.com/api/library/download/000569 (login) |
| BN3D-000568 | Mewtwo Acorazado — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mewtwo__BN3D-000568.jpg | https://blacknet3d.com/api/library/download/000568 (login) |
| BN3D-000567 | Psyduck en taza — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/psyduck-chill__BN3D-000567.jpg | https://blacknet3d.com/api/library/download/000567 (login) |
| BN3D-000566 | Totodile Articulated |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/totodile-articulated__BN3D-000566.jpg | https://blacknet3d.com/api/library/download/000566 (login) |
| BN3D-000565 | Pikachu con capucha de Mew — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-mew__BN3D-000565.jpg | https://blacknet3d.com/api/library/download/000565 (login) |
| BN3D-000564 | Snorlax — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/files__BN3D-000564.jpg | https://blacknet3d.com/api/library/download/000564 (login) |
| BN3D-000563 | Flexy Sylveon — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-sylveon__BN3D-000563.jpg | https://blacknet3d.com/api/library/download/000563 (login) |
| BN3D-000562 | Articuno — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/articuno__BN3D-000562.jpg | https://blacknet3d.com/api/library/download/000562 (login) |
| BN3D-000561 | Base Pokémon Tipo Eléctrico — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/base__BN3D-000561.jpg | https://blacknet3d.com/api/library/download/000561 (login) |
| BN3D-000560 | Base Pokébola Tipo Roca — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/base__BN3D-000560.jpg | https://blacknet3d.com/api/library/download/000560 (login) |
| BN3D-000559 | Base Pokémon Tipo Lucha — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/base__BN3D-000559.jpg | https://blacknet3d.com/api/library/download/000559 (login) |
| BN3D-000558 | Base Pokémon Tipo Fantasma — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/base__BN3D-000558.jpg | https://blacknet3d.com/api/library/download/000558 (login) |
| BN3D-000557 | Pokébola Snorlax — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/snorlax__BN3D-000557.jpg | https://blacknet3d.com/api/library/download/000557 (login) |
| BN3D-000556 | Pokébola Alada — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/dragonair__BN3D-000556.jpg | https://blacknet3d.com/api/library/download/000556 (login) |
| BN3D-000555 | Base |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/base__BN3D-000555.jpg | https://blacknet3d.com/api/library/download/000555 (login) |
| BN3D-000554 | Base Pokémon Tipo Bicho — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/base__BN3D-000554.jpg | https://blacknet3d.com/api/library/download/000554 (login) |
| BN3D-000553 | Base Pokémon Tipo Agua — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/base__BN3D-000553.jpg | https://blacknet3d.com/api/library/download/000553 (login) |
| BN3D-000552 | Base Pokémon Tipo Fuego — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/base__BN3D-000552.jpg | https://blacknet3d.com/api/library/download/000552 (login) |
| BN3D-000551 | Base Pokébola con flores — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/base__BN3D-000551.jpg | https://blacknet3d.com/api/library/download/000551 (login) |
| BN3D-000550 | Base Pokémon Tipo Aire — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/base__BN3D-000550.jpg | https://blacknet3d.com/api/library/download/000550 (login) |
| BN3D-000549 | Base Pokémon Tipo Planta — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/base__BN3D-000549.jpg | https://blacknet3d.com/api/library/download/000549 (login) |
| BN3D-000548 | Shy Gengar |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/shy-gengar__BN3D-000548.jpg | https://blacknet3d.com/api/library/download/000548 (login) |
| BN3D-000547 | Magmar — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/o3dlab__BN3D-000547.jpg | https://blacknet3d.com/api/library/download/000547 (login) |
| BN3D-000546 | Mewtwo |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mewtwo__BN3D-000546.jpg | https://blacknet3d.com/api/library/download/000546 (login) |
| BN3D-000545 | Bellsprout — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/bellsprout__BN3D-000545.jpg | https://blacknet3d.com/api/library/download/000545 (login) |
| BN3D-000544 | Sitting Gloom |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/sitting-gloom__BN3D-000544.jpg | https://blacknet3d.com/api/library/download/000544 (login) |
| BN3D-000543 | Diglett Dugtrio |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/diglett-dugtrio__BN3D-000543.jpg | https://blacknet3d.com/api/library/download/000543 (login) |
| BN3D-000542 | Yellow |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/yellow__BN3D-000542.jpg | https://blacknet3d.com/api/library/download/000542 (login) |
| BN3D-000541 | Flexy Lugia — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-print3dworld__BN3D-000541.jpg | https://blacknet3d.com/api/library/download/000541 (login) |
| BN3D-000540 | Print3dworld |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/print3dworld__BN3D-000540.jpg | https://blacknet3d.com/api/library/download/000540 (login) |
| BN3D-000539 | Pokébola de Darkrai — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/print3dworld__BN3D-000539.jpg | https://blacknet3d.com/api/library/download/000539 (login) |
| BN3D-000538 | Gengar en Taza — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/gengar-chill__BN3D-000538.jpg | https://blacknet3d.com/api/library/download/000538 (login) |
| BN3D-000537 | Pikachu |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu__BN3D-000537.jpg | https://blacknet3d.com/api/library/download/000537 (login) |
| BN3D-000536 | Keycaps de Bulbasaur — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/nomnom-figures__BN3D-000536.jpg | https://blacknet3d.com/api/library/download/000536 (login) |
| BN3D-000535 | Charmander |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/charmander__BN3D-000535.jpg | https://blacknet3d.com/api/library/download/000535 (login) |
| BN3D-000534 | Abra — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/files__BN3D-000534.jpg | https://blacknet3d.com/api/library/download/000534 (login) |
| BN3D-000533 | Staryu — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/files__BN3D-000533.jpg | https://blacknet3d.com/api/library/download/000533 (login) |
| BN3D-000532 | Mudkip — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mudkip__BN3D-000532.jpg | https://blacknet3d.com/api/library/download/000532 (login) |
| BN3D-000531 | Magnemite — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/files__BN3D-000531.jpg | https://blacknet3d.com/api/library/download/000531 (login) |
| BN3D-000530 | Kakuna — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/files__BN3D-000530.jpg | https://blacknet3d.com/api/library/download/000530 (login) |
| BN3D-000529 | Snorlax |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/snorlax__BN3D-000529.jpg | https://blacknet3d.com/api/library/download/000529 (login) |
| BN3D-000528 | Pikachu Zorua |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-zorua__BN3D-000528.jpg | https://blacknet3d.com/api/library/download/000528 (login) |
| BN3D-000527 | Pikachu Cosplay |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000527.jpg | https://blacknet3d.com/api/library/download/000527 (login) |
| BN3D-000526 | Pikachu disfrazado de Vaporeon — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000526.jpg | https://blacknet3d.com/api/library/download/000526 (login) |
| BN3D-000525 | Pikachu Cosplay |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000525.jpg | https://blacknet3d.com/api/library/download/000525 (login) |
| BN3D-000524 | Pikachu disfrazado de Treecko — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000524.jpg | https://blacknet3d.com/api/library/download/000524 (login) |
| BN3D-000523 | Pikachu con capucha de Torchic — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-torchic__BN3D-000523.jpg | https://blacknet3d.com/api/library/download/000523 (login) |
| BN3D-000522 | Pikachu con capucha de Terriermon — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-terriermon__BN3D-000522.jpg | https://blacknet3d.com/api/library/download/000522 (login) |
| BN3D-000521 | Pikachu cosplay Tauros — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-tauros__BN3D-000521.jpg | https://blacknet3d.com/api/library/download/000521 (login) |
| BN3D-000520 | Pikachu disfrazado de Sylveon — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-sylveon__BN3D-000520.jpg | https://blacknet3d.com/api/library/download/000520 (login) |
| BN3D-000519 | Pikachu Cosplay |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000519.jpg | https://blacknet3d.com/api/library/download/000519 (login) |
| BN3D-000518 | Pikachu disfrazado de Squirtle — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-squirtle__BN3D-000518.jpg | https://blacknet3d.com/api/library/download/000518 (login) |
| BN3D-000517 | Pikachu disfrazado de Sprigatito — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000517.jpg | https://blacknet3d.com/api/library/download/000517 (login) |
| BN3D-000516 | Pikachu Snorlax |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-snorlax__BN3D-000516.jpg | https://blacknet3d.com/api/library/download/000516 (login) |
| BN3D-000515 | Pikachu disfrazado de Slowpoke — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-slowpoke__BN3D-000515.jpg | https://blacknet3d.com/api/library/download/000515 (login) |
| BN3D-000514 | Pikachu con disfraz de Quaxly — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/quaxly__BN3D-000514.jpg | https://blacknet3d.com/api/library/download/000514 (login) |
| BN3D-000513 | Pikachu Oddish |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-oddish__BN3D-000513.jpg | https://blacknet3d.com/api/library/download/000513 (login) |
| BN3D-000512 | Pikachu Navideño — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-natal__BN3D-000512.jpg | https://blacknet3d.com/api/library/download/000512 (login) |
| BN3D-000511 | Pikachu disfrazado de Munchlax — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-munchlax__BN3D-000511.jpg | https://blacknet3d.com/api/library/download/000511 (login) |
| BN3D-000510 | Pikachu con Disfraz de Mudkip — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-mudkip__BN3D-000510.jpg | https://blacknet3d.com/api/library/download/000510 (login) |
| BN3D-000509 | Pikachu con disfraz de Mimikyu — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000509.jpg | https://blacknet3d.com/api/library/download/000509 (login) |
| BN3D-000508 | Pikachu disfrazado de Mew — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-mew__BN3D-000508.jpg | https://blacknet3d.com/api/library/download/000508 (login) |
| BN3D-000507 | Pikachu Leafeon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-leafeon__BN3D-000507.jpg | https://blacknet3d.com/api/library/download/000507 (login) |
| BN3D-000506 | Pikachu cosplay Jolteon — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-jolteon__BN3D-000506.jpg | https://blacknet3d.com/api/library/download/000506 (login) |
| BN3D-000505 | Pikachu disfrazado de Ivysaur — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/ivysaur__BN3D-000505.jpg | https://blacknet3d.com/api/library/download/000505 (login) |
| BN3D-000504 | Pikachu disfrazado de Glaceon — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-glaceon__BN3D-000504.jpg | https://blacknet3d.com/api/library/download/000504 (login) |
| BN3D-000503 | Pikachu Cosplay |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-cosplay__BN3D-000503.jpg | https://blacknet3d.com/api/library/download/000503 (login) |
| BN3D-000502 | Pikachu Cosplay Gastly — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-gastly__BN3D-000502.jpg | https://blacknet3d.com/api/library/download/000502 (login) |
| BN3D-000501 | Fuecoco |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/fuecoco__BN3D-000501.jpg | https://blacknet3d.com/api/library/download/000501 (login) |
| BN3D-000500 | Pikachu disfrazado de Flareon — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-flareon__BN3D-000500.jpg | https://blacknet3d.com/api/library/download/000500 (login) |
| BN3D-000499 | Pikachu Espeon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-espeon__BN3D-000499.jpg | https://blacknet3d.com/api/library/download/000499 (login) |
| BN3D-000498 | Raikou |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/raikou__BN3D-000498.jpg | https://blacknet3d.com/api/library/download/000498 (login) |
| BN3D-000497 | Suicune |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/suicune__BN3D-000497.jpg | https://blacknet3d.com/api/library/download/000497 (login) |
| BN3D-000496 | Pokébola de Mewtwo — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mewtwo__BN3D-000496.jpg | https://blacknet3d.com/api/library/download/000496 (login) |
| BN3D-000495 | Lugia |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lugia__BN3D-000495.jpg | https://blacknet3d.com/api/library/download/000495 (login) |
| BN3D-000494 | Lab |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lab__BN3D-000494.jpg | https://blacknet3d.com/api/library/download/000494 (login) |
| BN3D-000493 | James con Koffing y Meowth — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mpp-july__BN3D-000493.jpg | https://blacknet3d.com/api/library/download/000493 (login) |
| BN3D-000492 | Ditto de Ventana Multiparte — Pokémon | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/window-ditto__BN3D-000492.jpg | https://blacknet3d.com/api/library/download/000492 (login) |
| BN3D-000491 | Jigglypuff |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/jigglypuff__BN3D-000491.jpg | https://blacknet3d.com/api/library/download/000491 (login) |
| BN3D-000490 | Totodile para ventana — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/totodile-window__BN3D-000490.jpg | https://blacknet3d.com/api/library/download/000490 (login) |
| BN3D-000489 | Obj |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/obj__BN3D-000489.jpg | https://blacknet3d.com/api/library/download/000489 (login) |
| BN3D-000488 | Pokébola de Groudon — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/groudon__BN3D-000488.jpg | https://blacknet3d.com/api/library/download/000488 (login) |
| BN3D-000487 | Pokébola de Glaceon — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/glaceon__BN3D-000487.jpg | https://blacknet3d.com/api/library/download/000487 (login) |
| BN3D-000486 | Nidorina |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/nidorina__BN3D-000486.jpg | https://blacknet3d.com/api/library/download/000486 (login) |
| BN3D-000485 | Pokébola de Lugia — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lugia__BN3D-000485.jpg | https://blacknet3d.com/api/library/download/000485 (login) |
| BN3D-000484 | Snorlax |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/snorlax__BN3D-000484.jpg | https://blacknet3d.com/api/library/download/000484 (login) |
| BN3D-000483 | Gengar |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/gengar__BN3D-000483.jpg | https://blacknet3d.com/api/library/download/000483 (login) |
| BN3D-000482 | Haunter |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/haunter__BN3D-000482.jpg | https://blacknet3d.com/api/library/download/000482 (login) |
| BN3D-000481 | Pokébola de Gastly — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/gastly__BN3D-000481.jpg | https://blacknet3d.com/api/library/download/000481 (login) |
| BN3D-000480 | Mewtwo Culturista — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mewtwogymbro__BN3D-000480.jpg | https://blacknet3d.com/api/library/download/000480 (login) |
| BN3D-000479 | Pikachu Hombre Araña — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spiderman__BN3D-000479.jpg | https://blacknet3d.com/api/library/download/000479 (login) |
| BN3D-000478 | Mewtwo Venomizado — Pokémon x Marvel |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/obj__BN3D-000478.jpg | https://blacknet3d.com/api/library/download/000478 (login) |
| BN3D-000477 | Nidoking — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/nidoking__BN3D-000477.jpg | https://blacknet3d.com/api/library/download/000477 (login) |
| BN3D-000476 | Globo aerostático de Meowth — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/miau__BN3D-000476.jpg | https://blacknet3d.com/api/library/download/000476 (login) |
| BN3D-000474 | Lugia |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lugia__BN3D-000474.jpg | https://blacknet3d.com/api/library/download/000474 (login) |
| BN3D-000473 | Gengar — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/window-gengar__BN3D-000473.jpg | https://blacknet3d.com/api/library/download/000473 (login) |
| BN3D-000472 | Print3dworld |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/print3dworld__BN3D-000472.jpg | https://blacknet3d.com/api/library/download/000472 (login) |
| BN3D-000471 | Mudkip |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mudkip__BN3D-000471.jpg | https://blacknet3d.com/api/library/download/000471 (login) |
| BN3D-000470 | Pokébola de Zoroark — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/zoroark__BN3D-000470.jpg | https://blacknet3d.com/api/library/download/000470 (login) |
| BN3D-000469 | Zorua |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/zorua__BN3D-000469.jpg | https://blacknet3d.com/api/library/download/000469 (login) |
| BN3D-000467 | Figura Gengar — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/window__BN3D-000467.jpg | https://blacknet3d.com/api/library/download/000467 (login) |
| BN3D-000466 | Pokébola de Charizard — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/charizard__BN3D-000466.jpg | https://blacknet3d.com/api/library/download/000466 (login) |
| BN3D-000465 | Trubbish |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/trubbish__BN3D-000465.jpg | https://blacknet3d.com/api/library/download/000465 (login) |
| BN3D-000464 | Staryu — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/staryu__BN3D-000464.jpg | https://blacknet3d.com/api/library/download/000464 (login) |
| BN3D-000463 | Pokébola Bulbasaur San Valentín — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pokeball__BN3D-000463.jpg | https://blacknet3d.com/api/library/download/000463 (login) |
| BN3D-000462 | Huevos Pokémon x6 — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/huevo__BN3D-000462.jpg | https://blacknet3d.com/api/library/download/000462 (login) |
| BN3D-000461 | Ekans |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/ekans__BN3D-000461.jpg | https://blacknet3d.com/api/library/download/000461 (login) |
| BN3D-000460 | Pokébola de Cyndaquil — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/files__BN3D-000460.jpg | https://blacknet3d.com/api/library/download/000460 (login) |
| BN3D-000459 | Mew Adorno de Árbol — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mew__BN3D-000459.jpg | https://blacknet3d.com/api/library/download/000459 (login) |
| BN3D-000458 | Charizard Tejido — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/charizard-knitted__BN3D-000458.jpg | https://blacknet3d.com/api/library/download/000458 (login) |
| BN3D-000457 | Pikachu Gundam — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/gundam-original__BN3D-000457.jpg | https://blacknet3d.com/api/library/download/000457 (login) |
| BN3D-000456 | Gengar con Humo — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/gengar-split__BN3D-000456.jpg | https://blacknet3d.com/api/library/download/000456 (login) |
| BN3D-000455 | Squirtle Split |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/squirtle-split__BN3D-000455.jpg | https://blacknet3d.com/api/library/download/000455 (login) |
| BN3D-000454 | Pikachu — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-split__BN3D-000454.jpg | https://blacknet3d.com/api/library/download/000454 (login) |
| BN3D-000453 | Clone Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/clone-ball__BN3D-000453.jpg | https://blacknet3d.com/api/library/download/000453 (login) |
| BN3D-000452 | Celebi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/celebi__BN3D-000452.jpg | https://blacknet3d.com/api/library/download/000452 (login) |
| BN3D-000451 | Scyther |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/scyther__BN3D-000451.jpg | https://blacknet3d.com/api/library/download/000451 (login) |
| BN3D-000450 | Pikachu Flash — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/flash__BN3D-000450.jpg | https://blacknet3d.com/api/library/download/000450 (login) |
| BN3D-000449 | Window Gengar |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/window-gengar__BN3D-000449.jpg | https://blacknet3d.com/api/library/download/000449 (login) |
| BN3D-000448 | Snorlax — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/window-snorlax__BN3D-000448.jpg | https://blacknet3d.com/api/library/download/000448 (login) |
| BN3D-000447 | Window Psyduck |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/window-psyduck__BN3D-000447.jpg | https://blacknet3d.com/api/library/download/000447 (login) |
| BN3D-000446 | Metagross — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/metagross__BN3D-000446.jpg | https://blacknet3d.com/api/library/download/000446 (login) |
| BN3D-000444 | Mega Beedrill — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/obj__BN3D-000444.jpg | https://blacknet3d.com/api/library/download/000444 (login) |
| BN3D-000443 | Diglett Droide Espacial — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/starwats-diglett__BN3D-000443.jpg | https://blacknet3d.com/api/library/download/000443 (login) |
| BN3D-000442 | Starwars Psyduck |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/starwars-psyduck__BN3D-000442.jpg | https://blacknet3d.com/api/library/download/000442 (login) |
| BN3D-000441 | Pikachu Darth Vader — Pokémon x Star Wars |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/starwars-pikachu__BN3D-000441.jpg | https://blacknet3d.com/api/library/download/000441 (login) |
| BN3D-000440 | Mewtwo disfrazado de Darth Vader — Pokémon x Star Wars |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/starwars-mewtwo__BN3D-000440.jpg | https://blacknet3d.com/api/library/download/000440 (login) |
| BN3D-000439 | Starwars Jigglypuff |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/starwars-jigglypuff__BN3D-000439.jpg | https://blacknet3d.com/api/library/download/000439 (login) |
| BN3D-000438 | Gengar Marrón — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/starwars-gengar__BN3D-000438.jpg | https://blacknet3d.com/api/library/download/000438 (login) |
| BN3D-000437 | Mega Charizard X — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mega__BN3D-000437.jpg | https://blacknet3d.com/api/library/download/000437 (login) |
| BN3D-000436 | Free |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/free__BN3D-000436.jpg | https://blacknet3d.com/api/library/download/000436 (login) |
| BN3D-000435 | Articulated |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/articulated__BN3D-000435.jpg | https://blacknet3d.com/api/library/download/000435 (login) |
| BN3D-000434 | Flexy Charizard — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-charizard__BN3D-000434.jpg | https://blacknet3d.com/api/library/download/000434 (login) |
| BN3D-000433 | Pokébola Dialga — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/dialga__BN3D-000433.jpg | https://blacknet3d.com/api/library/download/000433 (login) |
| BN3D-000432 | Pokébola de Piplup — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/piplup__BN3D-000432.jpg | https://blacknet3d.com/api/library/download/000432 (login) |
| BN3D-000431 | Absol |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/absol__BN3D-000431.jpg | https://blacknet3d.com/api/library/download/000431 (login) |
| BN3D-000430 | Pokébola de Tyranitar — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/tyranitar__BN3D-000430.jpg | https://blacknet3d.com/api/library/download/000430 (login) |
| BN3D-000429 | O3dlab |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/o3dlab__BN3D-000429.jpg | https://blacknet3d.com/api/library/download/000429 (login) |
| BN3D-000427 | Lapras |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lapras__BN3D-000427.jpg | https://blacknet3d.com/api/library/download/000427 (login) |
| BN3D-000426 | James del Equipo Rocket — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/james__BN3D-000426.jpg | https://blacknet3d.com/api/library/download/000426 (login) |
| BN3D-000425 | Casa de Eevee — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/uploads__BN3D-000425.jpg | https://blacknet3d.com/api/library/download/000425 (login) |
| BN3D-000424 | Pikachu disfrazado de One Punch Man — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/files__BN3D-000424.jpg | https://blacknet3d.com/api/library/download/000424 (login) |
| BN3D-000423 | Bulbasaur — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pinbulba__BN3D-000423.jpg | https://blacknet3d.com/api/library/download/000423 (login) |
| BN3D-000421 | Soporte MagSafe de Pokébola Shiny Mega Absol — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/shiny__BN3D-000421.jpg | https://blacknet3d.com/api/library/download/000421 (login) |
| BN3D-000420 | Lucario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lucario__BN3D-000420.jpg | https://blacknet3d.com/api/library/download/000420 (login) |
| BN3D-000419 | Images |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/images__BN3D-000419.jpg | https://blacknet3d.com/api/library/download/000419 (login) |
| BN3D-000418 | Pokébola de Treecko — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/treecko__BN3D-000418.jpg | https://blacknet3d.com/api/library/download/000418 (login) |
| BN3D-000416 | Obj |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/obj__BN3D-000416.jpg | https://blacknet3d.com/api/library/download/000416 (login) |
| BN3D-000415 | Stls |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/stls__BN3D-000415.jpg | https://blacknet3d.com/api/library/download/000415 (login) |
| BN3D-000414 | Mega Scizor |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mega-scizor__BN3D-000414.jpg | https://blacknet3d.com/api/library/download/000414 (login) |
| BN3D-000413 | Pokébola de Suicune — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/suicune__BN3D-000413.jpg | https://blacknet3d.com/api/library/download/000413 (login) |
| BN3D-000412 | Pokébola de Lapras — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lapras__BN3D-000412.jpg | https://blacknet3d.com/api/library/download/000412 (login) |
| BN3D-000411 | Pokébola de Venomoth — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/venomoth__BN3D-000411.jpg | https://blacknet3d.com/api/library/download/000411 (login) |
| BN3D-000410 | Pokébola de Moltres — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/moltres__BN3D-000410.jpg | https://blacknet3d.com/api/library/download/000410 (login) |
| BN3D-000409 | Electrode |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/electrode__BN3D-000409.jpg | https://blacknet3d.com/api/library/download/000409 (login) |
| BN3D-000408 | Voltorb |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/voltorb__BN3D-000408.jpg | https://blacknet3d.com/api/library/download/000408 (login) |
| BN3D-000407 | Pokébola de Golbat — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/golbat__BN3D-000407.jpg | https://blacknet3d.com/api/library/download/000407 (login) |
| BN3D-000406 | Pokébola de Wigglytuff — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/wigglypuff__BN3D-000406.jpg | https://blacknet3d.com/api/library/download/000406 (login) |
| BN3D-000405 | Pokébola de Ninetales — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/ninetales__BN3D-000405.jpg | https://blacknet3d.com/api/library/download/000405 (login) |
| BN3D-000404 | Pokébola Jirachi — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/jirachi__BN3D-000404.jpg | https://blacknet3d.com/api/library/download/000404 (login) |
| BN3D-000403 | Pikachu con Poncho de Mega Charizard X — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu__BN3D-000403.jpg | https://blacknet3d.com/api/library/download/000403 (login) |
| BN3D-000402 | Pikachu con Poncho de Rayquaza — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu__BN3D-000402.jpg | https://blacknet3d.com/api/library/download/000402 (login) |
| BN3D-000401 | Pikachu con Poncho de Gengar — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-gengar-poncho__BN3D-000401.jpg | https://blacknet3d.com/api/library/download/000401 (login) |
| BN3D-000400 | Steelix — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/steelix__BN3D-000400.jpg | https://blacknet3d.com/api/library/download/000400 (login) |
| BN3D-000399 | Dragonite Champion |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/dragonite-champion__BN3D-000399.jpg | https://blacknet3d.com/api/library/download/000399 (login) |
| BN3D-000398 | Caja de cartas Pokébola Master Ball — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pokemon-card-storage-master-ball__BN3D-000398.jpg | https://blacknet3d.com/api/library/download/000398 (login) |
| BN3D-000397 | Ultra Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pokemon-card-storage-ultra-ball__BN3D-000397.jpg | https://blacknet3d.com/api/library/download/000397 (login) |
| BN3D-000396 | Pokébola Safari — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pokemon-card-storage-safari-ball__BN3D-000396.jpg | https://blacknet3d.com/api/library/download/000396 (login) |
| BN3D-000395 | Caja de Cartas Team Rocket — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pokemon-card-storage-team-rocket__BN3D-000395.jpg | https://blacknet3d.com/api/library/download/000395 (login) |
| BN3D-000394 | Pokébola Love Ball — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pokemon-card-storage-love-ball__BN3D-000394.jpg | https://blacknet3d.com/api/library/download/000394 (login) |
| BN3D-000393 | Caja Great Ball — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pokemon-card-storage-great-ball__BN3D-000393.jpg | https://blacknet3d.com/api/library/download/000393 (login) |
| BN3D-000392 | Pokébola de Machoke — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/machoke__BN3D-000392.jpg | https://blacknet3d.com/api/library/download/000392 (login) |
| BN3D-000390 | Pokébola Naruto — Naruto |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/naruto-ball__BN3D-000390.jpg | https://blacknet3d.com/api/library/download/000390 (login) |
| BN3D-000389 | Pokébola de Absol — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/absol-pokeball__BN3D-000389.jpg | https://blacknet3d.com/api/library/download/000389 (login) |
| BN3D-000388 | Minnie Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/minnie-ball__BN3D-000388.jpg | https://blacknet3d.com/api/library/download/000388 (login) |
| BN3D-000387 | Pokébola Señor Cara de Papa — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mr-potato-pokeball__BN3D-000387.jpg | https://blacknet3d.com/api/library/download/000387 (login) |
| BN3D-000386 | Houndour y Houndoom — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/houndour-evolution__BN3D-000386.jpg | https://blacknet3d.com/api/library/download/000386 (login) |
| BN3D-000385 | Picachu |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-poncho-gyarados__BN3D-000385.jpg | https://blacknet3d.com/api/library/download/000385 (login) |
| BN3D-000384 | Iron Man Pokeball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/iron-man-pokeball__BN3D-000384.jpg | https://blacknet3d.com/api/library/download/000384 (login) |
| BN3D-000383 | Pokébola de Charmeleon — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/charmeleon-v2__BN3D-000383.jpg | https://blacknet3d.com/api/library/download/000383 (login) |
| BN3D-000382 | Flexy Charizard Bebé — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-pocket-pets-baby-charizard__BN3D-000382.jpg | https://blacknet3d.com/api/library/download/000382 (login) |
| BN3D-000381 | Pokébola Ultraball — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/snorlax-ball__BN3D-000381.jpg | https://blacknet3d.com/api/library/download/000381 (login) |
| BN3D-000380 | Giveaway Models |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/giveaway-models__BN3D-000380.jpg | https://blacknet3d.com/api/library/download/000380 (login) |
| BN3D-000379 | Pokébola de Sylveon — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/sylveon-pokeball__BN3D-000379.jpg | https://blacknet3d.com/api/library/download/000379 (login) |
| BN3D-000378 | Pokébola de Swampert — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/swampert-pokeball__BN3D-000378.jpg | https://blacknet3d.com/api/library/download/000378 (login) |
| BN3D-000377 | Pokébola Jigglypuff — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/jigglypuff__BN3D-000377.jpg | https://blacknet3d.com/api/library/download/000377 (login) |
| BN3D-000376 | Mewtwo — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mewtwo__BN3D-000376.jpg | https://blacknet3d.com/api/library/download/000376 (login) |
| BN3D-000373 | Pokébola de Raichu — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/raichu-v2__BN3D-000373.jpg | https://blacknet3d.com/api/library/download/000373 (login) |
| BN3D-000372 | Flexy Charizard — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-charizard__BN3D-000372.jpg | https://blacknet3d.com/api/library/download/000372 (login) |
| BN3D-000367 | Jessie, James y Meowth — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pokemon-jessie-james-y-meowth__BN3D-000367.jpg | https://blacknet3d.com/api/library/download/000367 (login) |
| BN3D-000364 | Eevee — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/eevee-multicolor__BN3D-000364.jpg | https://blacknet3d.com/api/library/download/000364 (login) |
| BN3D-000361 | Pokébola Mega Blastoise — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mega-blastoise__BN3D-000361.jpg | https://blacknet3d.com/api/library/download/000361 (login) |
| BN3D-000360 | Jigglypuff con marcador — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/window-jigglypuff__BN3D-000360.jpg | https://blacknet3d.com/api/library/download/000360 (login) |
| BN3D-000359 | Charizard Urbano — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/urban-charizard-strong__BN3D-000359.jpg | https://blacknet3d.com/api/library/download/000359 (login) |
| BN3D-000358 | Mewtwo Urbano — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mewtwo-urban__BN3D-000358.jpg | https://blacknet3d.com/api/library/download/000358 (login) |
| BN3D-000356 | Umbreon oscuro — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/umbreon-venom__BN3D-000356.jpg | https://blacknet3d.com/api/library/download/000356 (login) |
| BN3D-000214 | Llaveros Pokémon x6 — Bulbasaur, Charmander, Gengar, Meowth, Pikachu y Squirtle — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-pokemon-key-chain-1-6__BN3D-000214.jpg | https://blacknet3d.com/api/library/download/000214 (login) |
| BN3D-000213 | Posavasos Pokémon x6 con Caja Pokébola — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pokemon-coasters-1-6__BN3D-000213.jpg | https://blacknet3d.com/api/library/download/000213 (login) |
| BN3D-000200 | Squirtle disfrazado de Michelangelo — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/squirtle-michelangelo__BN3D-000200.jpg | https://blacknet3d.com/api/library/download/000200 (login) |
| BN3D-000171 | Flexy Charizard — Pokémon |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/charizard-5-colors__BN3D-000171.jpg | https://blacknet3d.com/api/library/download/000171 (login) |

### stlflix (155)

#### Not commercialisable: protected brand (155)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| FLIX-000350 | Jarron Egipcio Cobra |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0350-jarron-egipcio-cobra.png | https://blacknet3d.com/api/library/download/000350 (login) |
| FLIX-000349 | Articulated Creepy Bunnies Darko |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0349-articulated-creepy-bunnies-darko.png | https://blacknet3d.com/api/library/download/000349 (login) |
| FLIX-000335 | Dragon De Piedra Bebe |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0335-dragon-de-piedra-bebe.png | https://blacknet3d.com/api/library/download/000335 (login) |
| FLIX-000289 | Acha De Batalla Vikinga |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0289-acha-de-batalla-vikinga.png | https://blacknet3d.com/api/library/download/000289 (login) |
| FLIX-000280 | Cuadro Ottawa |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0280-cuadro-ottawa.png | https://blacknet3d.com/api/library/download/000280 (login) |
| FLIX-000263 | Dude 1 |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0263-dude-1.png | https://blacknet3d.com/api/library/download/000263 (login) |
| FLIX-000262 | Elven Goblet |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0262-elven-goblet.png | https://blacknet3d.com/api/library/download/000262 (login) |
| FLIX-000261 | Gallo Articulado |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0261-gallo-articulado.png | https://blacknet3d.com/api/library/download/000261 (login) |
| FLIX-000260 | Fenix Fuego |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0260-fenix-fuego.png | https://blacknet3d.com/api/library/download/000260 (login) |
| FLIX-000259 | Sleep |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0259-sleep.png | https://blacknet3d.com/api/library/download/000259 (login) |
| FLIX-000258 | Cool |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0258-cool.png | https://blacknet3d.com/api/library/download/000258 (login) |
| FLIX-000257 | Minibuho |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0257-minibuho.png | https://blacknet3d.com/api/library/download/000257 (login) |
| FLIX-000196 | Mariachi Coat Hanger |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0196-mariachi-coat-hanger.png | https://blacknet3d.com/api/library/download/000196 (login) |
| FLIX-000153 | Hot Chocolate |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0153-hot-chocolate.png | https://blacknet3d.com/api/library/download/000153 (login) |
| FLIX-000147 | Alien Surprise |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0147-alien-surprise.png | https://blacknet3d.com/api/library/download/000147 (login) |
| FLIX-000140 | Cute Reindeer |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0140-cute-reindeer.png | https://blacknet3d.com/api/library/download/000140 (login) |
| FLIX-000139 | Gingerbread Keychain |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0139-gingerbread-keychain.png | https://blacknet3d.com/api/library/download/000139 (login) |
| FLIX-000138 | Snowy Christmas Village |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0138-snowy-christmas-village.png | https://blacknet3d.com/api/library/download/000138 (login) |
| FLIX-000137 | Snowalien |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0137-snowalien.png | https://blacknet3d.com/api/library/download/000137 (login) |
| FLIX-000136 | Penguinvader |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0136-penguinvader.png | https://blacknet3d.com/api/library/download/000136 (login) |
| FLIX-000135 | Gnome Phone Home |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0135-gnome-phone-home.png | https://blacknet3d.com/api/library/download/000135 (login) |
| FLIX-000134 | Supportive Santa |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0134-supportive-santa.png | https://blacknet3d.com/api/library/download/000134 (login) |
| FLIX-000133 | Jumping Christimas Tree |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0133-jumping-christimas-tree.png | https://blacknet3d.com/api/library/download/000133 (login) |
| FLIX-000132 | Carved Santa |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0132-carved-santa.png | https://blacknet3d.com/api/library/download/000132 (login) |
| FLIX-000131 | Endless Swirling Tree |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0131-endless-swirling-tree.png | https://blacknet3d.com/api/library/download/000131 (login) |
| FLIX-000130 | Santa Crew North Pole Lord |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0130-santa-crew-north-pole-lord.png | https://blacknet3d.com/api/library/download/000130 (login) |
| FLIX-000129 | Christmas Angel |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0129-christmas-angel.png | https://blacknet3d.com/api/library/download/000129 (login) |
| FLIX-000128 | Polar Bear |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0128-polar-bear.png | https://blacknet3d.com/api/library/download/000128 (login) |
| FLIX-000127 | Father Christmas Nordic |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0127-father-christmas-nordic.png | https://blacknet3d.com/api/library/download/000127 (login) |
| FLIX-000126 | Sugar Cat Cookie |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0126-sugar-cat-cookie.png | https://blacknet3d.com/api/library/download/000126 (login) |
| FLIX-000125 | Melting Snowman |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0125-melting-snowman.png | https://blacknet3d.com/api/library/download/000125 (login) |
| FLIX-000124 | Penguin Trinket Box |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0124-penguin-trinket-box.png | https://blacknet3d.com/api/library/download/000124 (login) |
| FLIX-000123 | Santa Workshop |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0123-santa-workshop.png | https://blacknet3d.com/api/library/download/000123 (login) |
| FLIX-000122 | Friendly Snowman |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0122-friendly-snowman.png | https://blacknet3d.com/api/library/download/000122 (login) |
| FLIX-000121 | Holiday Ornament |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0121-holiday-ornament.png | https://blacknet3d.com/api/library/download/000121 (login) |
| FLIX-000120 | Toy Factory |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0120-toy-factory.png | https://blacknet3d.com/api/library/download/000120 (login) |
| FLIX-000119 | Santa Crew Ruthless |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0119-santa-crew-ruthless.png | https://blacknet3d.com/api/library/download/000119 (login) |
| FLIX-000118 | Polar Bear Trinket Box |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0118-polar-bear-trinket-box.png | https://blacknet3d.com/api/library/download/000118 (login) |
| FLIX-000117 | Christmas Tree |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0117-christmas-tree.png | https://blacknet3d.com/api/library/download/000117 (login) |
| FLIX-000116 | Sugar Dog Cookie |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0116-sugar-dog-cookie.png | https://blacknet3d.com/api/library/download/000116 (login) |
| FLIX-000115 | Gift Maker Countdown |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0115-gift-maker-countdown.png | https://blacknet3d.com/api/library/download/000115 (login) |
| FLIX-000114 | Hooked Santa |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0114-hooked-santa.png | https://blacknet3d.com/api/library/download/000114 (login) |
| FLIX-000113 | Santa Crew Twinkle |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0113-santa-crew-twinkle.png | https://blacknet3d.com/api/library/download/000113 (login) |
| FLIX-000112 | Snow In Jumper |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0112-snow-in-jumper.png | https://blacknet3d.com/api/library/download/000112 (login) |
| FLIX-000111 | Cozy Fireplace |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0111-cozy-fireplace.png | https://blacknet3d.com/api/library/download/000111 (login) |
| FLIX-000110 | Father Christmas |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0110-father-christmas.png | https://blacknet3d.com/api/library/download/000110 (login) |
| FLIX-000109 | Father Christmas Steampunk |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0109-father-christmas-steampunk.png | https://blacknet3d.com/api/library/download/000109 (login) |
| FLIX-000108 | Sugar Dragon Cookie |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0108-sugar-dragon-cookie.png | https://blacknet3d.com/api/library/download/000108 (login) |
| FLIX-000107 | Casco Con Cuerno Nordico |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0107-casco-con-cuerno-nordico.png | https://blacknet3d.com/api/library/download/000107 (login) |
| FLIX-000106 | Elder Ankylosaurio Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0106-elder-ankylosaurio-flexible.png | https://blacknet3d.com/api/library/download/000106 (login) |
| FLIX-000105 | Pez Marlin |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0105-pez-marlin.png | https://blacknet3d.com/api/library/download/000105 (login) |
| FLIX-000104 | Pez Payaso Articulado |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0104-pez-payaso-articulado.png | https://blacknet3d.com/api/library/download/000104 (login) |
| FLIX-000103 | Rover Lunar 4x4 |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0103-rover-lunar-4x4.png | https://blacknet3d.com/api/library/download/000103 (login) |
| FLIX-000102 | Porta Llavero Astronauta Hombre |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0102-porta-llavero-astronauta-hombre.png | https://blacknet3d.com/api/library/download/000102 (login) |
| FLIX-000101 | Robot H4py |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0101-robot-h4py.png | https://blacknet3d.com/api/library/download/000101 (login) |
| FLIX-000100 | Rana Come Mariposas |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0100-rana-come-mariposas.png | https://blacknet3d.com/api/library/download/000100 (login) |
| FLIX-000099 | Escarabajo Ciervo |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0099-escarabajo-ciervo.png | https://blacknet3d.com/api/library/download/000099 (login) |
| FLIX-000098 | Juego Basketball Lanzador De Bola |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0098-juego-basketball-lanzador-de-bola.png | https://blacknet3d.com/api/library/download/000098 (login) |
| FLIX-000097 | Rana Exhibidor De Vino 2 |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0097-rana-exhibidor-de-vino-2.png | https://blacknet3d.com/api/library/download/000097 (login) |
| FLIX-000096 | Lagarto Articulado |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0096-lagarto-articulado.png | https://blacknet3d.com/api/library/download/000096 (login) |
| FLIX-000095 | Guerrero Gian Busto |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0095-guerrero-gian-busto.png | https://blacknet3d.com/api/library/download/000095 (login) |
| FLIX-000094 | Estatua Dragon Oriental |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0094-estatua-dragon-oriental.png | https://blacknet3d.com/api/library/download/000094 (login) |
| FLIX-000093 | Samurai Incienso |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0093-samurai-incienso.png | https://blacknet3d.com/api/library/download/000093 (login) |
| FLIX-000092 | Maceta Trophy 2 |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0092-maceta-trophy-2.png | https://blacknet3d.com/api/library/download/000092 (login) |
| FLIX-000091 | Tlamatini El Sabio Del Control Soporte Ps4 |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0091-tlamatini-el-sabio-del-control-soporte-ps4.png | https://blacknet3d.com/api/library/download/000091 (login) |
| FLIX-000090 | Torre De Dados Antiguo Templo |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0090-torre-de-dados-antiguo-templo.png | https://blacknet3d.com/api/library/download/000090 (login) |
| FLIX-000089 | Lampara Ada |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0089-lampara-ada.png | https://blacknet3d.com/api/library/download/000089 (login) |
| FLIX-000088 | Lampara Aguila |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0088-lampara-aguila.png | https://blacknet3d.com/api/library/download/000088 (login) |
| FLIX-000087 | Regadera De Elefante |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0087-regadera-de-elefante.png | https://blacknet3d.com/api/library/download/000087 (login) |
| FLIX-000086 | Dispenser Alimento De Pajaros |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0086-dispenser-alimento-de-pajaros.png | https://blacknet3d.com/api/library/download/000086 (login) |
| FLIX-000085 | Bulldog Frances Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0085-bulldog-frances-flexible.png | https://blacknet3d.com/api/library/download/000085 (login) |
| FLIX-000084 | The Cat |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0084-the-cat.png | https://blacknet3d.com/api/library/download/000084 (login) |
| FLIX-000083 | Moustruo Lago Ness |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0083-moustruo-lago-ness.png | https://blacknet3d.com/api/library/download/000083 (login) |
| FLIX-000082 | Boveda Roshmore |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0082-boveda-roshmore.png | https://blacknet3d.com/api/library/download/000082 (login) |
| FLIX-000081 | Tres Craneos Sabios |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0081-tres-craneos-sabios.png | https://blacknet3d.com/api/library/download/000081 (login) |
| FLIX-000080 | Lanzamiento De Hacha Vickingo |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0080-lanzamiento-de-hacha-vickingo.png | https://blacknet3d.com/api/library/download/000080 (login) |
| FLIX-000079 | Bebe Ankylosaurio Articulado |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0079-bebe-ankylosaurio-articulado.png | https://blacknet3d.com/api/library/download/000079 (login) |
| FLIX-000078 | Gran Tiburon Blanco |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0078-gran-tiburon-blanco.png | https://blacknet3d.com/api/library/download/000078 (login) |
| FLIX-000077 | Espiga Azul Articulado |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0077-espiga-azul-articulado.png | https://blacknet3d.com/api/library/download/000077 (login) |
| FLIX-000076 | Rover Lunar 4x6 |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0076-rover-lunar-4x6.png | https://blacknet3d.com/api/library/download/000076 (login) |
| FLIX-000075 | Porta Llavero Astronauta Mujer |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0075-porta-llavero-astronauta-mujer.png | https://blacknet3d.com/api/library/download/000075 (login) |
| FLIX-000074 | Mano Androide |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0074-mano-androide.png | https://blacknet3d.com/api/library/download/000074 (login) |
| FLIX-000073 | Escorpion Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0073-escorpion-flexible.png | https://blacknet3d.com/api/library/download/000073 (login) |
| FLIX-000072 | Escarabajo |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0072-escarabajo.png | https://blacknet3d.com/api/library/download/000072 (login) |
| FLIX-000071 | Trofeo Basketball |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0071-trofeo-basketball.png | https://blacknet3d.com/api/library/download/000071 (login) |
| FLIX-000070 | Rana Exhibidor De Vino |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0070-rana-exhibidor-de-vino.png | https://blacknet3d.com/api/library/download/000070 (login) |
| FLIX-000069 | Soporte Para Auricular King Cobra |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0069-soporte-para-auricular-king-cobra.png | https://blacknet3d.com/api/library/download/000069 (login) |
| FLIX-000068 | Dragon Legendario Articulado |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0068-dragon-legendario-articulado.png | https://blacknet3d.com/api/library/download/000068 (login) |
| FLIX-000067 | Jarron Dragon Oriental |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0067-jarron-dragon-oriental.png | https://blacknet3d.com/api/library/download/000067 (login) |
| FLIX-000066 | Jarron Silencioso |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0066-jarron-silencioso.png | https://blacknet3d.com/api/library/download/000066 (login) |
| FLIX-000065 | Maceta Trophy 3 |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0065-maceta-trophy-3.png | https://blacknet3d.com/api/library/download/000065 (login) |
| FLIX-000064 | Organizador Escritorio Totem |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0064-organizador-escritorio-totem.png | https://blacknet3d.com/api/library/download/000064 (login) |
| FLIX-000063 | Estatua Azteca Oroburus |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0063-estatua-azteca-oroburus.png | https://blacknet3d.com/api/library/download/000063 (login) |
| FLIX-000062 | Lampara Leon |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0062-lampara-leon.png | https://blacknet3d.com/api/library/download/000062 (login) |
| FLIX-000061 | Maceta Gnomo Mod 3 |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0061-maceta-gnomo-mod-3.png | https://blacknet3d.com/api/library/download/000061 (login) |
| FLIX-000060 | Nube Regador De Plantas |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0060-nube-regador-de-plantas.png | https://blacknet3d.com/api/library/download/000060 (login) |
| FLIX-000059 | Joyero Bichito De Luz |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0059-joyero-bichito-de-luz.png | https://blacknet3d.com/api/library/download/000059 (login) |
| FLIX-000058 | Gales De Pembroke Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0058-gales-de-pembroke-flexible.png | https://blacknet3d.com/api/library/download/000058 (login) |
| FLIX-000057 | Richard El Chihuahua |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0057-richard-el-chihuahua.png | https://blacknet3d.com/api/library/download/000057 (login) |
| FLIX-000056 | Elvis Alien |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0056-elvis-alien.png | https://blacknet3d.com/api/library/download/000056 (login) |
| FLIX-000055 | Portal De Telefono Lunar |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0055-portal-de-telefono-lunar.png | https://blacknet3d.com/api/library/download/000055 (login) |
| FLIX-000054 | Soporte Joystick Caraveras |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0054-soporte-joystick-caraveras.png | https://blacknet3d.com/api/library/download/000054 (login) |
| FLIX-000053 | Barco Vikingo Movil |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0053-barco-vikingo-movil.png | https://blacknet3d.com/api/library/download/000053 (login) |
| FLIX-000052 | Hanging Triceratops |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0052-hanging-triceratops.png | https://blacknet3d.com/api/library/download/000052 (login) |
| FLIX-000051 | Tiburon Martillo |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0051-tiburon-martillo.png | https://blacknet3d.com/api/library/download/000051 (login) |
| FLIX-000050 | Pirana Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0050-pirana-flexible.png | https://blacknet3d.com/api/library/download/000050 (login) |
| FLIX-000049 | Soporte Braso Robot |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0049-soporte-braso-robot.png | https://blacknet3d.com/api/library/download/000049 (login) |
| FLIX-000048 | Gabinete Espacial Estuche |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0048-gabinete-espacial-estuche.png | https://blacknet3d.com/api/library/download/000048 (login) |
| FLIX-000047 | Puerta Portal Espacial |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0047-puerta-portal-espacial.png | https://blacknet3d.com/api/library/download/000047 (login) |
| FLIX-000046 | Libelula Mueve Alas |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0046-libelula-mueve-alas.png | https://blacknet3d.com/api/library/download/000046 (login) |
| FLIX-000045 | Tarantula Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0045-tarantula-flexible.png | https://blacknet3d.com/api/library/download/000045 (login) |
| FLIX-000044 | Trofeo Futbol Americano |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0044-trofeo-futbol-americano.png | https://blacknet3d.com/api/library/download/000044 (login) |
| FLIX-000043 | Cocodrilo Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0043-cocodrilo-flexible.png | https://blacknet3d.com/api/library/download/000043 (login) |
| FLIX-000042 | Vibora De Arbusto Articulada |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0042-vibora-de-arbusto-articulada.png | https://blacknet3d.com/api/library/download/000042 (login) |
| FLIX-000041 | Pez Koi Lampara |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0041-pez-koi-lampara.png | https://blacknet3d.com/api/library/download/000041 (login) |
| FLIX-000040 | Dragon Exhibidor Botella |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0040-dragon-exhibidor-botella.png | https://blacknet3d.com/api/library/download/000040 (login) |
| FLIX-000039 | Jarron Sonrisa |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0039-jarron-sonrisa.png | https://blacknet3d.com/api/library/download/000039 (login) |
| FLIX-000038 | Maceta Zoh |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0038-maceta-zoh.png | https://blacknet3d.com/api/library/download/000038 (login) |
| FLIX-000037 | Caja Secreta Piramide |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0037-caja-secreta-piramide.png | https://blacknet3d.com/api/library/download/000037 (login) |
| FLIX-000036 | Porta Llavero Poder Del Jaguar |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0036-porta-llavero-poder-del-jaguar.png | https://blacknet3d.com/api/library/download/000036 (login) |
| FLIX-000035 | Lampara Alse |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0035-lampara-alse.png | https://blacknet3d.com/api/library/download/000035 (login) |
| FLIX-000034 | Maceta Gnomo 2 |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0034-maceta-gnomo-2.png | https://blacknet3d.com/api/library/download/000034 (login) |
| FLIX-000033 | Mansion Pajaros |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0033-mansion-pajaros.png | https://blacknet3d.com/api/library/download/000033 (login) |
| FLIX-000032 | Gato Esponjoso Articulado |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0032-gato-esponjoso-articulado.png | https://blacknet3d.com/api/library/download/000032 (login) |
| FLIX-000031 | Gato Esfinge Articulado |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0031-gato-esfinge-articulado.png | https://blacknet3d.com/api/library/download/000031 (login) |
| FLIX-000030 | Gorilla Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0030-gorilla-flexible.png | https://blacknet3d.com/api/library/download/000030 (login) |
| FLIX-000029 | Area 51 |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0029-area-51.png | https://blacknet3d.com/api/library/download/000029 (login) |
| FLIX-000028 | Candelabro |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0028-candelabro.png | https://blacknet3d.com/api/library/download/000028 (login) |
| FLIX-000027 | T Rex Craneo |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0027-t-rex-craneo.png | https://blacknet3d.com/api/library/download/000027 (login) |
| FLIX-000026 | Nothosaurus Articulado |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0026-nothosaurus-articulado.png | https://blacknet3d.com/api/library/download/000026 (login) |
| FLIX-000025 | Pez Pirarucu Articulado |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0025-pez-pirarucu-articulado.png | https://blacknet3d.com/api/library/download/000025 (login) |
| FLIX-000024 | Lanzador De Dado 2.0 |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0024-lanzador-de-dado-2-0.png | https://blacknet3d.com/api/library/download/000024 (login) |
| FLIX-000023 | Pulpo Borracho |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0023-pulpo-borracho.png | https://blacknet3d.com/api/library/download/000023 (login) |
| FLIX-000022 | Emojibot |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0022-emojibot.png | https://blacknet3d.com/api/library/download/000022 (login) |
| FLIX-000021 | Escarabajo Unicornio Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0021-escarabajo-unicornio-flexible.png | https://blacknet3d.com/api/library/download/000021 (login) |
| FLIX-000020 | Escarabajo De Pared |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0020-escarabajo-de-pared.png | https://blacknet3d.com/api/library/download/000020 (login) |
| FLIX-000019 | Hormiga Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0019-hormiga-flexible.png | https://blacknet3d.com/api/library/download/000019 (login) |
| FLIX-000018 | Trofeo Futbol Chilena |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0018-trofeo-futbol-chilena.png | https://blacknet3d.com/api/library/download/000018 (login) |
| FLIX-000017 | Camaleon Articulado |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0017-camaleon-articulado.png | https://blacknet3d.com/api/library/download/000017 (login) |
| FLIX-000016 | Python Exhibidor Vino |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0016-python-exhibidor-vino.png | https://blacknet3d.com/api/library/download/000016 (login) |
| FLIX-000015 | Abanico Zhe Shan |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0015-abanico-zhe-shan.png | https://blacknet3d.com/api/library/download/000015 (login) |
| FLIX-000014 | Panda Zen Botella Vino |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0014-panda-zen-botella-vino.png | https://blacknet3d.com/api/library/download/000014 (login) |
| FLIX-000013 | Maceta Trophy 1 |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0013-maceta-trophy-1.png | https://blacknet3d.com/api/library/download/000013 (login) |
| FLIX-000012 | Dragon De 2 Cabezas Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0012-dragon-de-2-cabezas-flexible.png | https://blacknet3d.com/api/library/download/000012 (login) |
| FLIX-000011 | Azteca Macuahuaitl |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0011-azteca-macuahuaitl.png | https://blacknet3d.com/api/library/download/000011 (login) |
| FLIX-000010 | Lampara Pegaso |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0010-lampara-pegaso.png | https://blacknet3d.com/api/library/download/000010 (login) |
| FLIX-000009 | Lampara Buho |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0009-lampara-buho.png | https://blacknet3d.com/api/library/download/000009 (login) |
| FLIX-000008 | Maceta Gnomo |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0008-maceta-gnomo.png | https://blacknet3d.com/api/library/download/000008 (login) |
| FLIX-000007 | Lampara Hongo |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0007-lampara-hongo.png | https://blacknet3d.com/api/library/download/000007 (login) |
| FLIX-000006 | Spike El Erizo Espinoso |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0006-spike-el-erizo-espinoso.png | https://blacknet3d.com/api/library/download/000006 (login) |
| FLIX-000005 | Bully Dog Bulldog Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0005-bully-dog-bulldog-flexible.png | https://blacknet3d.com/api/library/download/000005 (login) |
| FLIX-000004 | Yeti Flexible |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0004-yeti-flexible.png | https://blacknet3d.com/api/library/download/000004 (login) |
| FLIX-000003 | Lincoln Androide |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0003-lincoln-androide.png | https://blacknet3d.com/api/library/download/000003 (login) |
| FLIX-000002 | Dispensador Caramelos Calabaza Derretida |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0002-dispensador-caramelos-calabaza-derretida.png | https://blacknet3d.com/api/library/download/000002 (login) |
| FLIX-000001 | Spider |  | No | https://blacknet3d.com/wp-content/uploads/flixplus-legacy/flixplus-0001-spider.png | https://blacknet3d.com/api/library/download/000001 (login) |

### dragon ball (129)

#### Not commercialisable: protected brand (129)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004438 | Gohan |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/gohan__BN3D-004438.jpg | https://blacknet3d.com/api/library/download/004438 (login) |
| BN3D-004436 | Vegeta SSJ 4 fan art sin AMS multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/12/vegeta-ssj-4-fan-art-sin-ams-multiparts__BN3D-004436.jpg | https://blacknet3d.com/api/library/download/004436 (login) |
| BN3D-004392 | Vegeta Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/vegeta-chibi__BN3D-004392.jpg | https://blacknet3d.com/api/library/download/004392 (login) |
| BN3D-004305 | Vegeta |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/vegeta__BN3D-004305.jpg | https://blacknet3d.com/api/library/download/004305 (login) |
| BN3D-004291 | Trunks Super Saiyan Dragon Ball Z |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/trunks-super-saiyan-dragon-ball-z__BN3D-004291.jpg | https://blacknet3d.com/api/library/download/004291 (login) |
| BN3D-004169 | Majin Vegeta |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/majin-vegeta__BN3D-004169.jpg | https://blacknet3d.com/api/library/download/004169 (login) |
| BN3D-004166 | Future Gohan fan art sin AMS multipiezas | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/future-gohan-fan-art-sin-ams-multipiezas__BN3D-004166.jpg | https://blacknet3d.com/api/library/download/004166 (login) |
| BN3D-004111 | Broly Minion sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/broly-minion-sin-ams__BN3D-004111.jpg | https://blacknet3d.com/api/library/download/004111 (login) |
| BN3D-004079 | Goku Black |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/goku-black__BN3D-004079.jpg | https://blacknet3d.com/api/library/download/004079 (login) |
| BN3D-004078 | Vegeta SSJ 5 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/vegeta-ssj-5__BN3D-004078.jpg | https://blacknet3d.com/api/library/download/004078 (login) |
| BN3D-004077 | Dragon Ball — Gohan pose 2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/dragon-ball-gohan-pose-2__BN3D-004077.jpg | https://blacknet3d.com/api/library/download/004077 (login) |
| BN3D-003970 | Goku AirPods en partes |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/goku-airpods-en-partes__BN3D-003970.jpg | https://blacknet3d.com/api/library/download/003970 (login) |
| BN3D-003653 | Goku Namek Super Saiyan |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/goku-namek-super-saiyan__BN3D-003653.jpg | https://blacknet3d.com/api/library/download/003653 (login) |
| BN3D-003617 | Goku Super Saiyan 4 fan art No AMS multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/10/goku-super-saiyan-4-fan-art-no-ams-multiparts__BN3D-003617.jpg | https://blacknet3d.com/api/library/download/003617 (login) |
| BN3D-003616 | Maestro Roshi fan art No AMS multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/10/maestro-roshi-fan-art-no-ams-multiparts__BN3D-003616.jpg | https://blacknet3d.com/api/library/download/003616 (login) |
| BN3D-003615 | Androide 18 fan art No AMS multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/10/androide-18-fan-art-no-ams-multiparts__BN3D-003615.jpg | https://blacknet3d.com/api/library/download/003615 (login) |
| BN3D-003555 | Goku SSJ3 |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/goku-ssj3__BN3D-003555.jpg | https://blacknet3d.com/api/library/download/003555 (login) |
| BN3D-003539 | Goku Black Instinto Superior |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/goku-black-instinto-superior__BN3D-003539.jpg | https://blacknet3d.com/api/library/download/003539 (login) |
| BN3D-003537 | Blue Spray de Liquiir de Dragon Ball Super |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/blue-spray-de-liquiir-de-dragon-ball-super__BN3D-003537.jpg | https://blacknet3d.com/api/library/download/003537 (login) |
| BN3D-003526 | Majin Vegeta gran formato |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/majin-vegeta-gran-formato__BN3D-003526.jpg | https://blacknet3d.com/api/library/download/003526 (login) |
| BN3D-003525 | Goku Rose — Dragon Ball Super |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/goku-rose-dragon-ball-super__BN3D-003525.jpg | https://blacknet3d.com/api/library/download/003525 (login) |
| BN3D-003474 | Vegeta EXODIAN (Arlia Planet) |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/vegeta-exodian-arlia-planet__BN3D-003474.jpg | https://blacknet3d.com/api/library/download/003474 (login) |
| BN3D-003435 | Dragon Ball — Gohan SSJ |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/dragon-ball-gohan-ssj__BN3D-003435.jpg | https://blacknet3d.com/api/library/download/003435 (login) |
| BN3D-003434 | Dragon Ball — MutenRoshi V2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/dragon-ball-mutenroshi-v2__BN3D-003434.jpg | https://blacknet3d.com/api/library/download/003434 (login) |
| BN3D-003432 | Jiren de 59 cm |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/jiren-de-59-cm__BN3D-003432.jpg | https://blacknet3d.com/api/library/download/003432 (login) |
| BN3D-003430 | Freezer Forma Final |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/freezer-forma-final__BN3D-003430.jpg | https://blacknet3d.com/api/library/download/003430 (login) |
| BN3D-003429 | Freezer Dorado |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/freezer-dorado__BN3D-003429.jpg | https://blacknet3d.com/api/library/download/003429 (login) |
| BN3D-003428 | Black Frieza 485 mm |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/black-frieza-485-mm__BN3D-003428.jpg | https://blacknet3d.com/api/library/download/003428 (login) |
| BN3D-003413 | Android 18 de Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/android-18-de-dragon-ball__BN3D-003413.jpg | https://blacknet3d.com/api/library/download/003413 (login) |
| BN3D-003412 | Bulma de Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/bulma-de-dragon-ball__BN3D-003412.jpg | https://blacknet3d.com/api/library/download/003412 (login) |
| BN3D-003394 | Busto de Goku Ultra Instinto |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/busto-de-goku-ultra-instinto__BN3D-003394.jpg | https://blacknet3d.com/api/library/download/003394 (login) |
| BN3D-003251 | Vegeta Saga de Namek |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/vegeta-saga-de-namek__BN3D-003251.jpg | https://blacknet3d.com/api/library/download/003251 (login) |
| BN3D-003219 | Son Goku Urban Vibes |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/son-goku-urban-vibes__BN3D-003219.jpg | https://blacknet3d.com/api/library/download/003219 (login) |
| BN3D-003217 | Vegeta Urban Vibes |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/vegeta-urban-vibes__BN3D-003217.jpg | https://blacknet3d.com/api/library/download/003217 (login) |
| BN3D-003215 | Goku urbano No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/09/goku-urbano-no-ams__BN3D-003215.jpg | https://blacknet3d.com/api/library/download/003215 (login) |
| BN3D-003204 | Bulma |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/bulma__BN3D-003204.jpg | https://blacknet3d.com/api/library/download/003204 (login) |
| BN3D-003026 | Figura de Bulma DBZ |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/figura-de-bulma-dbz__BN3D-003026.jpg | https://blacknet3d.com/api/library/download/003026 (login) |
| BN3D-003022 | Shenron flexy con cabeza móvil |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/shenron-flexy-con-cabeza-movil__BN3D-003022.jpg | https://blacknet3d.com/api/library/download/003022 (login) |
| BN3D-002949 | Gothenks Fan Art (No AMS-Multipart) | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/gothenks-fan-art-no-ams-multipart__BN3D-002949.jpg | https://blacknet3d.com/api/library/download/002949 (login) |
| BN3D-002946 | Vegeta Super Saiyajin |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/vegeta-super-saiyajin__BN3D-002946.jpg | https://blacknet3d.com/api/library/download/002946 (login) |
| BN3D-002944 | Dragon Ball — Mr. Satan |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/dragon-ball-mr-satan__BN3D-002944.jpg | https://blacknet3d.com/api/library/download/002944 (login) |
| BN3D-002941 | Goku en partes |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/goku-en-partes__BN3D-002941.jpg | https://blacknet3d.com/api/library/download/002941 (login) |
| BN3D-002940 | Kid Goku |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/kid-goku__BN3D-002940.jpg | https://blacknet3d.com/api/library/download/002940 (login) |
| BN3D-002939 | Broly Fan Art (No AMS-Multipart) | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/broly-fan-art-no-ams-multipart__BN3D-002939.jpg | https://blacknet3d.com/api/library/download/002939 (login) |
| BN3D-002930 | Cráneo de Goku SSJ |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/craneo-de-goku-ssj__BN3D-002930.jpg | https://blacknet3d.com/api/library/download/002930 (login) |
| BN3D-002928 | Cráneo Goku |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/craneo-goku__BN3D-002928.jpg | https://blacknet3d.com/api/library/download/002928 (login) |
| BN3D-002920 | Chi-Chi (Criança) de Dragon Ball, 20 cm, multi piezas | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/chi-chi-crianca-de-dragon-ball-20-cm-multi-piezas__BN3D-002920.jpg | https://blacknet3d.com/api/library/download/002920 (login) |
| BN3D-002886 | Vegeta chibi urbano streetwear (sin AMS, multipartes) | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/vegeta-chibi-urbano-streetwear-sin-ams-multipartes__BN3D-002886.jpg | https://blacknet3d.com/api/library/download/002886 (login) |
| BN3D-002864 | Beerus fan art No AMS multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/beerus-fan-art-no-ams-multiparts__BN3D-002864.jpg | https://blacknet3d.com/api/library/download/002864 (login) |
| BN3D-002834 | Gohan Bestia Funko 27 cm No necesita AMS Montaje fácil |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/gohan-bestia-funko-27-cm-no-necesita-ams-montaje-facil__BN3D-002834.jpg | https://blacknet3d.com/api/library/download/002834 (login) |
| BN3D-002832 | Vegeta Funko Chibi 24 cm No necesita AMS Montaje fácil |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/vegeta-funko-chibi-24-cm-no-necesita-ams-montaje-facil__BN3D-002832.jpg | https://blacknet3d.com/api/library/download/002832 (login) |
| BN3D-002831 | Goku Black Rose Funko 28 cm sin AMS fácil montaje | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/goku-black-rose-funko-28-cm-sin-ams-facil-montaje__BN3D-002831.jpg | https://blacknet3d.com/api/library/download/002831 (login) |
| BN3D-002830 | Broly Funko 28.5 cm No AMS Fácil montaje | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/broly-funko-28-5-cm-no-ams-facil-montaje__BN3D-002830.jpg | https://blacknet3d.com/api/library/download/002830 (login) |
| BN3D-002817 | Bulma de Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/bulma-de-dragon-ball__BN3D-002817.jpg | https://blacknet3d.com/api/library/download/002817 (login) |
| BN3D-002811 | Goku Super Saiyan God 30 11cm. Sin AMS Montaje fácil | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/goku-super-saiyan-god-30-11cm-sin-ams-montaje-facil__BN3D-002811.jpg | https://blacknet3d.com/api/library/download/002811 (login) |
| BN3D-002764 | Jiren sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/jiren-sin-ams__BN3D-002764.jpg | https://blacknet3d.com/api/library/download/002764 (login) |
| BN3D-002762 | Golden Frieza multiparte | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/golden-frieza-multiparte__BN3D-002762.jpg | https://blacknet3d.com/api/library/download/002762 (login) |
| BN3D-002758 | Omega Shenron (Sin AMS) | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/omega-shenron-sin-ams__BN3D-002758.jpg | https://blacknet3d.com/api/library/download/002758 (login) |
| BN3D-002757 | Lord Beerus |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lord-beerus__BN3D-002757.jpg | https://blacknet3d.com/api/library/download/002757 (login) |
| BN3D-002756 | Ultra Ego Vegeta |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/ultra-ego-vegeta__BN3D-002756.jpg | https://blacknet3d.com/api/library/download/002756 (login) |
| BN3D-002755 | Super Saiyan 3 Goku |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/super-saiyan-3-goku__BN3D-002755.jpg | https://blacknet3d.com/api/library/download/002755 (login) |
| BN3D-002511 | Casa de Kami |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/casa-de-kami__BN3D-002511.jpg | https://blacknet3d.com/api/library/download/002511 (login) |
| BN3D-002508 | Pack de miniaturas de Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pack-de-miniaturas-de-dragon-ball__BN3D-002508.jpg | https://blacknet3d.com/api/library/download/002508 (login) |
| BN3D-002491 | Goku Super Saiyan 3 Dragon Fist de Namek Studio |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/goku-super-saiyan-3-dragon-fist-de-namek-studio__BN3D-002491.jpg | https://blacknet3d.com/api/library/download/002491 (login) |
| BN3D-002487 | Goku Daima vs Gomah |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/goku-daima-vs-gomah__BN3D-002487.jpg | https://blacknet3d.com/api/library/download/002487 (login) |
| BN3D-002473 | Vidriera — Goku |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/vidriera-goku__BN3D-002473.jpg | https://blacknet3d.com/api/library/download/002473 (login) |
| BN3D-002453 | Clickers de Dragon Ball 1-7 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/clickers-de-dragon-ball-1-7__BN3D-002453.jpg | https://blacknet3d.com/api/library/download/002453 (login) |
| BN3D-002442 | Lámpara de escritorio Goku SSJ4 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-escritorio-goku-ssj4__BN3D-002442.jpg | https://blacknet3d.com/api/library/download/002442 (login) |
| BN3D-002435 | Lámpara Dragonball |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-dragonball__BN3D-002435.jpg | https://blacknet3d.com/api/library/download/002435 (login) |
| BN3D-002402 | Goku Black Fan Art (No AMS-Multipart) Dragon Ball Super | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/goku-black-fan-art-no-ams-multipart-dragon-ball-super__BN3D-002402.jpg | https://blacknet3d.com/api/library/download/002402 (login) |
| BN3D-002391 | Tapa vaso Goku Sayayín |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/tapa-vaso-goku-sayayin__BN3D-002391.jpg | https://blacknet3d.com/api/library/download/002391 (login) |
| BN3D-002319 | Todos Broly |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/todos-broly__BN3D-002319.jpg | https://blacknet3d.com/api/library/download/002319 (login) |
| BN3D-002318 | Piccolo fan art sin AMS multiparte de Dragon Ball | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/piccolo-fan-art-sin-ams-multiparte-de-dragon-ball__BN3D-002318.jpg | https://blacknet3d.com/api/library/download/002318 (login) |
| BN3D-002274 | Son Goku Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/son-goku-dragon-ball__BN3D-002274.jpg | https://blacknet3d.com/api/library/download/002274 (login) |
| BN3D-002266 | Vegeta Super Saiyan 4 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/vegeta-super-saiyan-4__BN3D-002266.jpg | https://blacknet3d.com/api/library/download/002266 (login) |
| BN3D-002257 | Vegeta de Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/vegeta-de-dragon-ball__BN3D-002257.jpg | https://blacknet3d.com/api/library/download/002257 (login) |
| BN3D-002256 | Vegito — Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/vegito-dragon-ball__BN3D-002256.jpg | https://blacknet3d.com/api/library/download/002256 (login) |
| BN3D-002246 | Goku Luz de Shenron |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/goku-luz-de-shenron__BN3D-002246.jpg | https://blacknet3d.com/api/library/download/002246 (login) |
| BN3D-002243 | Lámpara de sombra de mesa de Goku saltando |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-sombra-de-mesa-de-goku-saltando__BN3D-002243.jpg | https://blacknet3d.com/api/library/download/002243 (login) |
| BN3D-002239 | Lámpara Dragon Ball – Son Goku, aura de energía, luz DIY |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-dragon-ball-son-goku-aura-de-energia-luz-diy__BN3D-002239.jpg | https://blacknet3d.com/api/library/download/002239 (login) |
| BN3D-002238 | Lámpara Explosión de Energía de Goku – Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-explosion-de-energia-de-goku-dragon-ball__BN3D-002238.jpg | https://blacknet3d.com/api/library/download/002238 (login) |
| BN3D-002235 | Majin Vegeta lámpara de sombra |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/majin-vegeta-lampara-de-sombra__BN3D-002235.jpg | https://blacknet3d.com/api/library/download/002235 (login) |
| BN3D-002185 | Zeno Sama de Dragon Ball Super |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/zeno-sama-de-dragon-ball-super__BN3D-002185.jpg | https://blacknet3d.com/api/library/download/002185 (login) |
| BN3D-002182 | Vegeta Ultra Ego |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/vegeta-ultra-ego__BN3D-002182.jpg | https://blacknet3d.com/api/library/download/002182 (login) |
| BN3D-002177 | Gohan Bestia |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/gohan-bestia__BN3D-002177.jpg | https://blacknet3d.com/api/library/download/002177 (login) |
| BN3D-002171 | Yamcha y Bulma — Dragon Ball Clasic |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/yamcha-y-bulma-dragon-ball-clasic__BN3D-002171.jpg | https://blacknet3d.com/api/library/download/002171 (login) |
| BN3D-002165 | Gohan Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/gohan-dragon-ball__BN3D-002165.jpg | https://blacknet3d.com/api/library/download/002165 (login) |
| BN3D-002164 | Dragon Ball — Gotenks SSJ3 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/dragon-ball-gotenks-ssj3__BN3D-002164.jpg | https://blacknet3d.com/api/library/download/002164 (login) |
| BN3D-002128 | Broly |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/broly__BN3D-002128.jpg | https://blacknet3d.com/api/library/download/002128 (login) |
| BN3D-002099 | Cell de Dragon Ball Z |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/cell-de-dragon-ball-z__BN3D-002099.jpg | https://blacknet3d.com/api/library/download/002099 (login) |
| BN3D-002094 | Piccolo Daima |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/piccolo-daima__BN3D-002094.jpg | https://blacknet3d.com/api/library/download/002094 (login) |
| BN3D-002092 | Vegeta Daima |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/vegeta-daima__BN3D-002092.jpg | https://blacknet3d.com/api/library/download/002092 (login) |
| BN3D-002088 | Krillin Kid de Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/krillin-kid-de-dragon-ball__BN3D-002088.jpg | https://blacknet3d.com/api/library/download/002088 (login) |
| BN3D-002087 | Blue Spray Awamo |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/blue-spray-awamo__BN3D-002087.jpg | https://blacknet3d.com/api/library/download/002087 (login) |
| BN3D-002086 | Majin Buu |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/majin-buu__BN3D-002086.jpg | https://blacknet3d.com/api/library/download/002086 (login) |
| BN3D-002067 | Percha Goku |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/percha-goku__BN3D-002067.jpg | https://blacknet3d.com/api/library/download/002067 (login) |
| BN3D-001848 | Dragon Ball — Broly SSJ Lendário |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/dragon-ball-broly-ssj-lendario__BN3D-001848.jpg | https://blacknet3d.com/api/library/download/001848 (login) |
| BN3D-001836 | Officer Rhu – Dragon Ball Launch |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/officer-rhu-dragon-ball-launch__BN3D-001836.jpg | https://blacknet3d.com/api/library/download/001836 (login) |
| BN3D-001806 | Vegeta Transformación SSJ4 GT |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/vegeta-transformacion-ssj4-gt__BN3D-001806.jpg | https://blacknet3d.com/api/library/download/001806 (login) |
| BN3D-001790 | Dragon Ball — Krilin |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/dragon-ball-krilin__BN3D-001790.jpg | https://blacknet3d.com/api/library/download/001790 (login) |
| BN3D-001741 | Broly |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/broly__BN3D-001741.jpg | https://blacknet3d.com/api/library/download/001741 (login) |
| BN3D-001727 | Goku SSJ3 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/goku-ssj3__BN3D-001727-1.jpg | https://blacknet3d.com/api/library/download/001727 (login) |
| BN3D-001686 | Goku Black |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/goku-black__BN3D-001686.jpg | https://blacknet3d.com/api/library/download/001686 (login) |
| BN3D-001661 | Gohan SSJ Fan Art No AMS Multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/gohan-ssj-fan-art-no-ams-multipart__BN3D-001661.jpg | https://blacknet3d.com/api/library/download/001661 (login) |
| BN3D-001659 | Vegeta |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/vegeta__BN3D-001659.jpg | https://blacknet3d.com/api/library/download/001659 (login) |
| BN3D-001658 | Goku |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/goku__BN3D-001658.jpg | https://blacknet3d.com/api/library/download/001658 (login) |
| BN3D-001597 | Goku DB |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/goku-db__BN3D-001597.jpg | https://blacknet3d.com/api/library/download/001597 (login) |
| BN3D-001546 | Gogeta |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/gogeta__BN3D-001546.jpg | https://blacknet3d.com/api/library/download/001546 (login) |
| BN3D-001481 | Vegeta Flexi multicolor | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/vegeta-flexi-multicolor__BN3D-001481.jpg | https://blacknet3d.com/api/library/download/001481 (login) |
| BN3D-001439 | Gogeta Arise |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/gogeta-arise__BN3D-001439.jpg | https://blacknet3d.com/api/library/download/001439 (login) |
| BN3D-001438 | Mini Goku con anteojos de sol |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mini-goku-con-anteojos-de-sol__BN3D-001438.jpg | https://blacknet3d.com/api/library/download/001438 (login) |
| BN3D-001437 | North Kaio del Norte Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/north-kaio-del-norte-dragon-ball__BN3D-001437.jpg | https://blacknet3d.com/api/library/download/001437 (login) |
| BN3D-001436 | Freeza — Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/freeza-dragon-ball__BN3D-001436.jpg | https://blacknet3d.com/api/library/download/001436 (login) |
| BN3D-001340 | Piccolo Supreme 1-6 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/piccolo-supreme-1-6__BN3D-001340.jpg | https://blacknet3d.com/api/library/download/001340 (login) |
| BN3D-001335 | Gohan bestia Arise |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/gohan-bestia-arise__BN3D-001335.jpg | https://blacknet3d.com/api/library/download/001335 (login) |
| BN3D-001258 | Piccolo tejido multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/piccolo-tejido-multipartes__BN3D-001258.jpg | https://blacknet3d.com/api/library/download/001258 (login) |
| BN3D-001242 | Golden Frieza Tejido Multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/golden-frieza-tejido-multipartes__BN3D-001242.jpg | https://blacknet3d.com/api/library/download/001242 (login) |
| BN3D-001194 | Goku Ultra Instinto |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/goku-ultra-instinto__BN3D-001194.jpg | https://blacknet3d.com/api/library/download/001194 (login) |
| BN3D-001188 | Majin Buu |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/majin-buu__BN3D-001188.jpg | https://blacknet3d.com/api/library/download/001188 (login) |
| BN3D-001187 | Vegeta Ultra Ego — Dragon Ball Z |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/vegeta-ultra-ego-dragon-ball-z__BN3D-001187.jpg | https://blacknet3d.com/api/library/download/001187 (login) |
| BN3D-001140 | Majin Buu Kid |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/majin-buu-kid__BN3D-001140.jpg | https://blacknet3d.com/api/library/download/001140 (login) |
| BN3D-001139 | Jiren Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/jiren-dragon-ball__BN3D-001139.jpg | https://blacknet3d.com/api/library/download/001139 (login) |
| BN3D-001129 | Dragon Ball — Muten Roshi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/dragon-ball-muten-roshi__BN3D-001129.jpg | https://blacknet3d.com/api/library/download/001129 (login) |
| BN3D-001122 | Perfect Cell Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/perfect-cell-dragon-ball__BN3D-001122.jpg | https://blacknet3d.com/api/library/download/001122 (login) |
| BN3D-001120 | Freezer vs Gohan |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/freezer-vs-gohan__BN3D-001120.jpg | https://blacknet3d.com/api/library/download/001120 (login) |
| BN3D-001116 | Master Roshi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/master-roshi__BN3D-001116.jpg | https://blacknet3d.com/api/library/download/001116 (login) |
| BN3D-001113 | Máquina del tiempo de Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/maquina-del-tiempo-de-dragon-ball__BN3D-001113.jpg | https://blacknet3d.com/api/library/download/001113 (login) |
| BN3D-001084 | Goku SSJ3 Namek Studio |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/goku-ssj3-namek-studio__BN3D-001084.jpg | https://blacknet3d.com/api/library/download/001084 (login) |
| BN3D-001064 | Goku SSJ4 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/goku-ssj4__BN3D-001064.jpg | https://blacknet3d.com/api/library/download/001064 (login) |

### marvel (100)

#### Not commercialisable: protected brand (100)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004432 | Iron Man multipart sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/12/iron-man-multipart-sin-ams__BN3D-004432.jpg | https://blacknet3d.com/api/library/download/004432 (login) |
| BN3D-004292 | Superior Spider-Man |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/superior-spider-man__BN3D-004292.jpg | https://blacknet3d.com/api/library/download/004292 (login) |
| BN3D-004183 | Thanos Infinity Gauntlet |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/thanos-infinity-gauntlet__BN3D-004183.jpg | https://blacknet3d.com/api/library/download/004183 (login) |
| BN3D-004147 | Varita mágica giratoria de Hulk |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-hulk__BN3D-004147.jpg | https://blacknet3d.com/api/library/download/004147 (login) |
| BN3D-004130 | Varita mágica giratoria de Hulk |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-hulk__BN3D-004130.jpg | https://blacknet3d.com/api/library/download/004130 (login) |
| BN3D-004040 | Balde de palomitas de Doctor Doom inspirado en Marvel |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/balde-de-palomitas-de-doctor-doom-inspirado-en-marvel__BN3D-004040.jpg | https://blacknet3d.com/api/library/download/004040 (login) |
| BN3D-003997 | Gladiator Hulk dividido con claves |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/gladiator-hulk-dividido-con-claves__BN3D-003997.jpg | https://blacknet3d.com/api/library/download/003997 (login) |
| BN3D-003721 | Spider-Man soporte para control multicolor | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/spider-man-soporte-para-control-multicolor__BN3D-003721.jpg | https://blacknet3d.com/api/library/download/003721 (login) |
| BN3D-003710 | Pack completo de Marvel Infinity |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/pack-completo-de-marvel-infinity__BN3D-003710.jpg | https://blacknet3d.com/api/library/download/003710 (login) |
| BN3D-003699 | Spider-Man Mini |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/spider-man-mini__BN3D-003699.jpg | https://blacknet3d.com/api/library/download/003699 (login) |
| BN3D-003640 | Soporte para control de Wolverine |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-control-de-wolverine__BN3D-003640.jpg | https://blacknet3d.com/api/library/download/003640 (login) |
| BN3D-003624 | Cyberpop Venompool Buildplate |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/cyberpop-venompool-buildplate__BN3D-003624.jpg | https://blacknet3d.com/api/library/download/003624 (login) |
| BN3D-003567 | Armadura Mark 39 Gemini de Iron Man |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/armadura-mark-39-gemini-de-iron-man__BN3D-003567.jpg | https://blacknet3d.com/api/library/download/003567 (login) |
| BN3D-003508 | She Hulk de los Cuatro Fantásticos |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/she-hulk-de-los-cuatro-fantasticos__BN3D-003508.jpg | https://blacknet3d.com/api/library/download/003508 (login) |
| BN3D-003390 | Deadpool Duck |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/deadpool-duck__BN3D-003390.jpg | https://blacknet3d.com/api/library/download/003390 (login) |
| BN3D-003312 | Máscara de Deadpool embrujada: La pesadilla de Halloween |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/mascara-de-deadpool-embrujada-la-pesadilla-de-halloween__BN3D-003312.jpg | https://blacknet3d.com/api/library/download/003312 (login) |
| BN3D-003243 | Scarlet Witch |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/scarlet-witch__BN3D-003243.jpg | https://blacknet3d.com/api/library/download/003243 (login) |
| BN3D-003234 | Juggernaut de Marvel Comics |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/juggernaut-de-marvel-comics__BN3D-003234.jpg | https://blacknet3d.com/api/library/download/003234 (login) |
| BN3D-003232 | Doctor Doom Thanos Spine Execution |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/doctor-doom-thanos-spine-execution__BN3D-003232.jpg | https://blacknet3d.com/api/library/download/003232 (login) |
| BN3D-003080 | Hulk |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/hulk__BN3D-003080.jpg | https://blacknet3d.com/api/library/download/003080 (login) |
| BN3D-003023 | Wasp de Marvel |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/wasp-de-marvel__BN3D-003023.jpg | https://blacknet3d.com/api/library/download/003023 (login) |
| BN3D-002937 | Groot Busto Póster (No soportado) |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/groot-busto-poster-no-soportado__BN3D-002937.jpg | https://blacknet3d.com/api/library/download/002937 (login) |
| BN3D-002897 | Torso de Spiderman palomera |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/torso-de-spiderman-palomera__BN3D-002897.jpg | https://blacknet3d.com/api/library/download/002897 (login) |
| BN3D-002786 | Casco texturizado de Miles Morales PS5 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/casco-texturizado-de-miles-morales-ps5__BN3D-002786.jpg | https://blacknet3d.com/api/library/download/002786 (login) |
| BN3D-002785 | Figura modular BRICK de Spiderman clásico de 16" |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/figura-modular-brick-de-spiderman-clasico-de-16__BN3D-002785.jpg | https://blacknet3d.com/api/library/download/002785 (login) |
| BN3D-002783 | Soporte para auriculares — Deadpool |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-auriculares-deadpool__BN3D-002783.jpg | https://blacknet3d.com/api/library/download/002783 (login) |
| BN3D-002782 | Casco clásico de Spider-Man |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/casco-clasico-de-spider-man__BN3D-002782.jpg | https://blacknet3d.com/api/library/download/002782 (login) |
| BN3D-002687 | Pikachu Capitán América Sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/pikachu-capitan-america-sin-ams__BN3D-002687.jpg | https://blacknet3d.com/api/library/download/002687 (login) |
| BN3D-002686 | Spider Man — Pikachu sin AMS (múltiples partes) | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/spider-man-pikachu-sin-ams-multiples-partes__BN3D-002686.jpg | https://blacknet3d.com/api/library/download/002686 (login) |
| BN3D-002685 | Deadpool — Pikachu No se requiere AMS (Multipiezas) | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/deadpool-pikachu-no-se-requiere-ams-multipiezas__BN3D-002685.jpg | https://blacknet3d.com/api/library/download/002685 (login) |
| BN3D-002542 | Stitch X Ironman multi partes sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/stitch-x-ironman-multi-partes-sin-ams__BN3D-002542.jpg | https://blacknet3d.com/api/library/download/002542 (login) |
| BN3D-002530 | Hulk figura articulada 1:12 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/hulk-figura-articulada-1-12__BN3D-002530.jpg | https://blacknet3d.com/api/library/download/002530 (login) |
| BN3D-002490 | Póster de Wolverine para PS5 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/poster-de-wolverine-para-ps5__BN3D-002490.jpg | https://blacknet3d.com/api/library/download/002490 (login) |
| BN3D-002481 | Casco de Wolverine gato con agujeros v3 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/casco-de-wolverine-gato-con-agujeros-v3__BN3D-002481.jpg | https://blacknet3d.com/api/library/download/002481 (login) |
| BN3D-002467 | Taz Wolverine No AMS multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/taz-wolverine-no-ams-multiparts__BN3D-002467.jpg | https://blacknet3d.com/api/library/download/002467 (login) |
| BN3D-002463 | Bruja Escarlata |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/bruja-escarlata__BN3D-002463.jpg | https://blacknet3d.com/api/library/download/002463 (login) |
| BN3D-002417 | Casco de Hulk Brand New Day |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/casco-de-hulk-brand-new-day__BN3D-002417.jpg | https://blacknet3d.com/api/library/download/002417 (login) |
| BN3D-002393 | Vaso Spider-Man |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/vaso-spider-man__BN3D-002393.jpg | https://blacknet3d.com/api/library/download/002393 (login) |
| BN3D-002369 | Deadpool Escape |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/deadpool-escape__BN3D-002369.jpg | https://blacknet3d.com/api/library/download/002369 (login) |
| BN3D-002365 | Spider-Man Warhammer |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spider-man-warhammer__BN3D-002365.jpg | https://blacknet3d.com/api/library/download/002365 (login) |
| BN3D-002354 | Iron Man figura de acción |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/iron-man-figura-de-accion__BN3D-002354.jpg | https://blacknet3d.com/api/library/download/002354 (login) |
| BN3D-002353 | Funko Pop Spider-Man |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/funko-pop-spider-man__BN3D-002353.jpg | https://blacknet3d.com/api/library/download/002353 (login) |
| BN3D-002335 | Popeye y Punisher versión multipart AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/popeye-y-punisher-version-multipart-ams__BN3D-002335.jpg | https://blacknet3d.com/api/library/download/002335 (login) |
| BN3D-002308 | Deadpool componible |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/deadpool-componible__BN3D-002308.jpg | https://blacknet3d.com/api/library/download/002308 (login) |
| BN3D-002262 | Thanos |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/thanos__BN3D-002262.jpg | https://blacknet3d.com/api/library/download/002262 (login) |
| BN3D-002250 | Wolverine |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/wolverine__BN3D-002250.jpg | https://blacknet3d.com/api/library/download/002250 (login) |
| BN3D-002209 | Doctor Octopus Spider-Man |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/doctor-octopus-spider-man__BN3D-002209.jpg | https://blacknet3d.com/api/library/download/002209 (login) |
| BN3D-002208 | Spider-Man de seda |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spider-man-de-seda__BN3D-002208.jpg | https://blacknet3d.com/api/library/download/002208 (login) |
| BN3D-002205 | Mary Jane Spider Man |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/mary-jane-spider-man__BN3D-002205.jpg | https://blacknet3d.com/api/library/download/002205 (login) |
| BN3D-002161 | Gambit Marvel |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/gambit-marvel__BN3D-002161.jpg | https://blacknet3d.com/api/library/download/002161 (login) |
| BN3D-002159 | Doctor Strange |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/doctor-strange__BN3D-002159.jpg | https://blacknet3d.com/api/library/download/002159 (login) |
| BN3D-002158 | Spider-Man: No Way Home |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spider-man-no-way-home__BN3D-002158.jpg | https://blacknet3d.com/api/library/download/002158 (login) |
| BN3D-002157 | Guante de Iron Man de alta poligonización de MK 2 a MK 45 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/guante-de-iron-man-de-alta-poligonizacion-de-mk-2-a-mk-45__BN3D-002157.jpg | https://blacknet3d.com/api/library/download/002157 (login) |
| BN3D-002149 | Spider-Man Brand New Day |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spider-man-brand-new-day__BN3D-002149.jpg | https://blacknet3d.com/api/library/download/002149 (login) |
| BN3D-002141 | Spiderman vs Venom |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spiderman-vs-venom__BN3D-002141.jpg | https://blacknet3d.com/api/library/download/002141 (login) |
| BN3D-002139 | Soporte épico de Spider-Man estándar |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-epico-de-spider-man-estandar__BN3D-002139.jpg | https://blacknet3d.com/api/library/download/002139 (login) |
| BN3D-002138 | Spiderman Museum |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spiderman-museum__BN3D-002138.jpg | https://blacknet3d.com/api/library/download/002138 (login) |
| BN3D-002137 | Disfraz completo de Agent Venom |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/disfraz-completo-de-agent-venom__BN3D-002137.jpg | https://blacknet3d.com/api/library/download/002137 (login) |
| BN3D-002091 | Hulk Book Nook |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/hulk-book-nook__BN3D-002091.jpg | https://blacknet3d.com/api/library/download/002091 (login) |
| BN3D-001792 | Wolverine |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/wolverine__BN3D-001792.jpg | https://blacknet3d.com/api/library/download/001792 (login) |
| BN3D-001779 | Groot y Rocket para el hogar |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/groot-y-rocket-para-el-hogar__BN3D-001779.jpg | https://blacknet3d.com/api/library/download/001779 (login) |
| BN3D-001720 | Mano de Iron Man para lámpara LED |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mano-de-iron-man-para-lampara-led__BN3D-001720.jpg | https://blacknet3d.com/api/library/download/001720 (login) |
| BN3D-001718 | Garras de Wolverine |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/garras-de-wolverine__BN3D-001718.jpg | https://blacknet3d.com/api/library/download/001718 (login) |
| BN3D-001717 | Mano de Hulk |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mano-de-hulk__BN3D-001717.jpg | https://blacknet3d.com/api/library/download/001717 (login) |
| BN3D-001648 | The Punisher |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/the-punisher__BN3D-001648.jpg | https://blacknet3d.com/api/library/download/001648 (login) |
| BN3D-001645 | Mary Jane Watson |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mary-jane-watson__BN3D-001645.jpg | https://blacknet3d.com/api/library/download/001645 (login) |
| BN3D-001622 | Groot Potter Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/groot-potter-chibi__BN3D-001622.jpg | https://blacknet3d.com/api/library/download/001622 (login) |
| BN3D-001423 | Hulk chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/hulk-chibi__BN3D-001423.jpg | https://blacknet3d.com/api/library/download/001423 (login) |
| BN3D-001419 | Chibi Deadpool |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/chibi-deadpool__BN3D-001419.jpg | https://blacknet3d.com/api/library/download/001419 (login) |
| BN3D-001398 | Spider-Man 2 PS5 Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spider-man-2-ps5-chibi__BN3D-001398.jpg | https://blacknet3d.com/api/library/download/001398 (login) |
| BN3D-001386 | Spider-Man 2099 Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spider-man-2099-chibi__BN3D-001386.jpg | https://blacknet3d.com/api/library/download/001386 (login) |
| BN3D-001346 | VENOM |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/venom__BN3D-001346.jpg | https://blacknet3d.com/api/library/download/001346 (login) |
| BN3D-001310 | Venom Multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/venom-multipart__BN3D-001310.jpg | https://blacknet3d.com/api/library/download/001310 (login) |
| BN3D-001296 | Wolverine tejido crochet multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/wolverine-tejido-crochet-multipart__BN3D-001296.jpg | https://blacknet3d.com/api/library/download/001296 (login) |
| BN3D-001266 | Deadpool tejido multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/deadpool-tejido-multipartes__BN3D-001266.jpg | https://blacknet3d.com/api/library/download/001266 (login) |
| BN3D-001180 | Spider-Man Venomizado |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spider-man-venomizado__BN3D-001180.jpg | https://blacknet3d.com/api/library/download/001180 (login) |
| BN3D-001131 | Escultura de Captain America Winter Soldier |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/escultura-de-captain-america-winter-soldier__BN3D-001131.jpg | https://blacknet3d.com/api/library/download/001131 (login) |
| BN3D-001100 | Armadura superior de Captain America Endgame |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/armadura-superior-de-captain-america-endgame__BN3D-001100.jpg | https://blacknet3d.com/api/library/download/001100 (login) |
| BN3D-001067 | Wolverine |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/wolverine__BN3D-001067.jpg | https://blacknet3d.com/api/library/download/001067 (login) |
| BN3D-001066 | Spider-Man |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spider-man__BN3D-001066.jpg | https://blacknet3d.com/api/library/download/001066 (login) |
| BN3D-001059 | Iron Man multiparte sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/iron-man-multiparte-sin-ams__BN3D-001059.jpg | https://blacknet3d.com/api/library/download/001059 (login) |
| BN3D-001018 | Armas de Deadpool Rivals |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/armas-de-deadpool-rivals__BN3D-001018.jpg | https://blacknet3d.com/api/library/download/001018 (login) |
| BN3D-001017 | Casco Deadpool Rivals |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/casco-deadpool-rivals__BN3D-001017.jpg | https://blacknet3d.com/api/library/download/001017 (login) |
| BN3D-001008 | Casco de Black Panther Rivals |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/casco-de-black-panther-rivals__BN3D-001008.jpg | https://blacknet3d.com/api/library/download/001008 (login) |
| BN3D-001007 | Máscara Derpy de Spider-Man |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-derpy-de-spider-man__BN3D-001007.jpg | https://blacknet3d.com/api/library/download/001007 (login) |
| BN3D-001002 | Máscara de Captain America Rivals |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-de-captain-america-rivals__BN3D-001002.jpg | https://blacknet3d.com/api/library/download/001002 (login) |
| BN3D-000998 | Hello Kitty Deadpool |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/hello-kitty-deadpool__BN3D-000998.jpg | https://blacknet3d.com/api/library/download/000998 (login) |
| BN3D-000997 | Máscara de Captain Deadpool |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-de-captain-deadpool__BN3D-000997.jpg | https://blacknet3d.com/api/library/download/000997 (login) |
| BN3D-000996 | Máscara de Deadpool 3 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-de-deadpool-3__BN3D-000996.jpg | https://blacknet3d.com/api/library/download/000996 (login) |
| BN3D-000663 | Ironman Headphone Comunidad 3D Full |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/ironman-headphone-comunidad-3d-full__BN3D-000663.jpg | https://blacknet3d.com/api/library/download/000663 (login) |
| BN3D-000662 | Captain America Headphone Stand |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/captain-america-headphone-stand__BN3D-000662.jpg | https://blacknet3d.com/api/library/download/000662 (login) |
| BN3D-000661 | Spiderman Headphones Stand |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spiderman-headphones-stand__BN3D-000661.jpg | https://blacknet3d.com/api/library/download/000661 (login) |
| BN3D-000657 | Iron Man — Soporte para auriculares |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/iron-man-headphone-stand-zone__BN3D-000657.jpg | https://blacknet3d.com/api/library/download/000657 (login) |
| BN3D-000620 | Llavero Venom — Marvel |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-venom-marvel__BN3D-000620.jpg | https://blacknet3d.com/api/library/download/000620 (login) |
| BN3D-000352 | Hulk — Marvel |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/hulk__BN3D-000352.jpg | https://blacknet3d.com/api/library/download/000352 (login) |
| BN3D-000348 | Llaveros de símbolos de Avengers — Marvel |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/avengers__BN3D-000348.jpg | https://blacknet3d.com/api/library/download/000348 (login) |
| BN3D-000347 | Llavero Logo de Avengers — Marvel |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-marvel-avengers-logo__BN3D-000347.jpg | https://blacknet3d.com/api/library/download/000347 (login) |
| BN3D-000336 | Llavero Mjolnir — Marvel |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/thor-s-hammer__BN3D-000336.jpg | https://blacknet3d.com/api/library/download/000336 (login) |
| BN3D-000162 | Spider-Man Noir — Marvel |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spider-man-noir__BN3D-000162.jpg | https://blacknet3d.com/api/library/download/000162 (login) |
| BN3D-000159 | Spider-Man en Póster — Marvel |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spiderman-concert-poster__BN3D-000159.jpg | https://blacknet3d.com/api/library/download/000159 (login) |

### animales (93)

#### Commercialisable candidates: To verify (93)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004325 | Dragón bebé elástico antiestrés PiP sin AMS sin soportes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/dragon-bebe-elastico-antiestres-pip-sin-ams-sin-soportes__BN3D-004325.jpg | https://blacknet3d.com/api/library/download/004325 (login) |
| BN3D-004318 | Gato de resorte antiestrés |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/gato-de-resorte-antiestres__BN3D-004318.jpg | https://blacknet3d.com/api/library/download/004318 (login) |
| BN3D-004248 | Dragon de fruta del dragón con huevo |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/dragon-de-fruta-del-dragon-con-huevo__BN3D-004248.jpg | https://blacknet3d.com/api/library/download/004248 (login) |
| BN3D-004247 | Dragón gato |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/dragon-gato__BN3D-004247.jpg | https://blacknet3d.com/api/library/download/004247 (login) |
| BN3D-004209 | dragón con ojos v2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/dragon-con-ojos-v2__BN3D-004209.jpg | https://blacknet3d.com/api/library/download/004209 (login) |
| BN3D-004206 | perezoso con ojos |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/perezoso-con-ojos__BN3D-004206.jpg | https://blacknet3d.com/api/library/download/004206 (login) |
| BN3D-004204 | Monster Bunny |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/monster-bunny__BN3D-004204.jpg | https://blacknet3d.com/api/library/download/004204 (login) |
| BN3D-004142 | Varita mágica giratoria de jirafa |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-jirafa__BN3D-004142.jpg | https://blacknet3d.com/api/library/download/004142 (login) |
| BN3D-004073 | Jirafa juguete fidget articulada y cute |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/jirafa-juguete-fidget-articulada-y-cute__BN3D-004073.jpg | https://blacknet3d.com/api/library/download/004073 (login) |
| BN3D-004071 | Dragón barbudo valiente |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/dragon-barbudo-valiente__BN3D-004071.jpg | https://blacknet3d.com/api/library/download/004071 (login) |
| BN3D-004068 | Elefante excitado |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/elefante-excitado__BN3D-004068.jpg | https://blacknet3d.com/api/library/download/004068 (login) |
| BN3D-004052 | Guerrero gato |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/guerrero-gato__BN3D-004052.jpg | https://blacknet3d.com/api/library/download/004052 (login) |
| BN3D-004003 | Porta bolígrafos mono |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/porta-boligrafos-mono__BN3D-004003.jpg | https://blacknet3d.com/api/library/download/004003 (login) |
| BN3D-003664 | León feliz decorativo multi pieza | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/leon-feliz-decorativo-multi-pieza__BN3D-003664.jpg | https://blacknet3d.com/api/library/download/003664 (login) |
| BN3D-003554 | Gato caballero con espada meme No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/gato-caballero-con-espada-meme-no-ams__BN3D-003554.jpg | https://blacknet3d.com/api/library/download/003554 (login) |
| BN3D-003535 | Dragón lindo clicker |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/dragon-lindo-clicker__BN3D-003535.jpg | https://blacknet3d.com/api/library/download/003535 (login) |
| BN3D-003497 | SnowPuff Dragon |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/snowpuff-dragon__BN3D-003497.jpg | https://blacknet3d.com/api/library/download/003497 (login) |
| BN3D-003408 | Dragón multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/dragon-multipartes__BN3D-003408.jpg | https://blacknet3d.com/api/library/download/003408 (login) |
| BN3D-003388 | Doctor Octopus Duck |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/doctor-octopus-duck__BN3D-003388.jpg | https://blacknet3d.com/api/library/download/003388 (login) |
| BN3D-003360 | Oso de peluche azul muerto |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/oso-de-peluche-azul-muerto__BN3D-003360.jpg | https://blacknet3d.com/api/library/download/003360 (login) |
| BN3D-003352 | Morbid Bear para escritorio y llavero |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/morbid-bear-para-escritorio-y-llavero__BN3D-003352.jpg | https://blacknet3d.com/api/library/download/003352 (login) |
| BN3D-003304 | Pawpular: locura de maíz dulce |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/pawpular-locura-de-maiz-dulce__BN3D-003304.jpg | https://blacknet3d.com/api/library/download/003304 (login) |
| BN3D-003303 | Kitty Cat Mummy Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/kitty-cat-mummy-flexi__BN3D-003303.jpg | https://blacknet3d.com/api/library/download/003303 (login) |
| BN3D-003262 | Dragón verde |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/dragon-verde__BN3D-003262.jpg | https://blacknet3d.com/api/library/download/003262 (login) |
| BN3D-003258 | Perfil de impresión multicolor de ballena esperma | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/perfil-de-impresion-multicolor-de-ballena-esperma__BN3D-003258.jpg | https://blacknet3d.com/api/library/download/003258 (login) |
| BN3D-003257 | Lámpara de dragón y llama |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/lampara-de-dragon-y-llama__BN3D-003257.jpg | https://blacknet3d.com/api/library/download/003257 (login) |
| BN3D-003155 | Dragon Up |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/dragon-up__BN3D-003155.jpg | https://blacknet3d.com/api/library/download/003155 (login) |
| BN3D-003154 | Dragón |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/dragon__BN3D-003154.jpg | https://blacknet3d.com/api/library/download/003154 (login) |
| BN3D-003145 | Shaun The Sheep |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/shaun-the-sheep__BN3D-003145.jpg | https://blacknet3d.com/api/library/download/003145 (login) |
| BN3D-003141 | Caballo triste |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/caballo-triste__BN3D-003141.jpg | https://blacknet3d.com/api/library/download/003141 (login) |
| BN3D-003122 | Pulpo zombi articulado |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/pulpo-zombi-articulado__BN3D-003122.jpg | https://blacknet3d.com/api/library/download/003122 (login) |
| BN3D-003094 | Crazy Cat |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/crazy-cat__BN3D-003094.jpg | https://blacknet3d.com/api/library/download/003094 (login) |
| BN3D-003078 | Vaca escocesa |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/vaca-escocesa__BN3D-003078.jpg | https://blacknet3d.com/api/library/download/003078 (login) |
| BN3D-003050 | Llavero tigre |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-tigre__BN3D-003050.jpg | https://blacknet3d.com/api/library/download/003050 (login) |
| BN3D-002878 | Luna, a Cabeça de Gato Malvado da Ação Delta |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/luna-a-cabeca-de-gato-malvado-da-acao-delta__BN3D-002878.jpg | https://blacknet3d.com/api/library/download/002878 (login) |
| BN3D-002773 | Dragón bebé durmiendo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/dragon-bebe-durmiendo__BN3D-002773.jpg | https://blacknet3d.com/api/library/download/002773 (login) |
| BN3D-002566 | Gato de Cheshire |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/gato-de-cheshire__BN3D-002566.jpg | https://blacknet3d.com/api/library/download/002566 (login) |
| BN3D-002531 | Conejito articulado flexible de Pascua con cola esponjosa y llavero |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/conejito-articulado-flexible-de-pascua-con-cola-esponjosa-y-llavero__BN3D-002531.jpg | https://blacknet3d.com/api/library/download/002531 (login) |
| BN3D-002480 | Mini pulpo tejido articulado y llavero |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mini-pulpo-tejido-articulado-y-llavero__BN3D-002480.jpg | https://blacknet3d.com/api/library/download/002480 (login) |
| BN3D-002405 | Llavero magnético de perro, conejo y pollito |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/llavero-magnetico-de-perro-conejo-y-pollito__BN3D-002405.jpg | https://blacknet3d.com/api/library/download/002405 (login) |
| BN3D-002404 | Mejor juntos – llavero magnético de oso, gato y panda |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mejor-juntos-llavero-magnetico-de-oso-gato-y-panda__BN3D-002404.jpg | https://blacknet3d.com/api/library/download/002404 (login) |
| BN3D-002324 | Diadema con orejas de gato |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/diadema-con-orejas-de-gato__BN3D-002324.jpg | https://blacknet3d.com/api/library/download/002324 (login) |
| BN3D-002090 | Sunny el perezoso flexible |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sunny-el-perezoso-flexible__BN3D-002090.jpg | https://blacknet3d.com/api/library/download/002090 (login) |
| BN3D-002066 | Soporte del Gato Sonriente, Alicia en el País de las Maravillas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-del-gato-sonriente-alicia-en-el-pais-de-las-maravillas__BN3D-002066.jpg | https://blacknet3d.com/api/library/download/002066 (login) |
| BN3D-002012 | Sharkybara |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sharkybara__BN3D-002012.jpg | https://blacknet3d.com/api/library/download/002012 (login) |
| BN3D-002011 | Clip para bolsa de tiburón con calavera |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/clip-para-bolsa-de-tiburon-con-calavera__BN3D-002011.jpg | https://blacknet3d.com/api/library/download/002011 (login) |
| BN3D-002006 | Caja botín de gato kawaii |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caja-botin-de-gato-kawaii__BN3D-002006.jpg | https://blacknet3d.com/api/library/download/002006 (login) |
| BN3D-001973 | Oso del bosque |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/oso-del-bosque__BN3D-001973.jpg | https://blacknet3d.com/api/library/download/001973 (login) |
| BN3D-001970 | Dragón Flexi del Cielo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dragon-flexi-del-cielo__BN3D-001970.jpg | https://blacknet3d.com/api/library/download/001970 (login) |
| BN3D-001969 | Flexi Fox |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexi-fox__BN3D-001969.jpg | https://blacknet3d.com/api/library/download/001969 (login) |
| BN3D-001968 | Dragón Flexi Legend |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dragon-flexi-legend__BN3D-001968.jpg | https://blacknet3d.com/api/library/download/001968 (login) |
| BN3D-001967 | Perro Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/perro-flexi__BN3D-001967.jpg | https://blacknet3d.com/api/library/download/001967 (login) |
| BN3D-001966 | Dragón antiguo flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dragon-antiguo-flexi__BN3D-001966.jpg | https://blacknet3d.com/api/library/download/001966 (login) |
| BN3D-001957 | Perro con un premio |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/perro-con-un-premio__BN3D-001957.jpg | https://blacknet3d.com/api/library/download/001957 (login) |
| BN3D-001951 | Lámpara enchufable con mirada de gato |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-enchufable-con-mirada-de-gato__BN3D-001951.jpg | https://blacknet3d.com/api/library/download/001951 (login) |
| BN3D-001943 | Skalmatian |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/skalmatian__BN3D-001943.jpg | https://blacknet3d.com/api/library/download/001943 (login) |
| BN3D-001926 | Anty Penguin |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/anty-penguin__BN3D-001926.jpg | https://blacknet3d.com/api/library/download/001926 (login) |
| BN3D-001887 | Merlot el pulpo soporte para vino |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/merlot-el-pulpo-soporte-para-vino__BN3D-001887.jpg | https://blacknet3d.com/api/library/download/001887 (login) |
| BN3D-001874 | Dragon anciano del bosque |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dragon-anciano-del-bosque__BN3D-001874.jpg | https://blacknet3d.com/api/library/download/001874 (login) |
| BN3D-001873 | Dragón bebé del bosque |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dragon-bebe-del-bosque__BN3D-001873.jpg | https://blacknet3d.com/api/library/download/001873 (login) |
| BN3D-001867 | Regadera con forma de elefante |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/regadera-con-forma-de-elefante__BN3D-001867.jpg | https://blacknet3d.com/api/library/download/001867 (login) |
| BN3D-001832 | Spike Bull Dog Peaky Blinders – Urban Vibes Fan Art |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/spike-bull-dog-peaky-blinders-urban-vibes-fan-art__BN3D-001832.jpg | https://blacknet3d.com/api/library/download/001832 (login) |
| BN3D-001606 | Gato escape fallido versión final AMS |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gato-escape-fallido-version-final-ams__BN3D-001606.jpg | https://blacknet3d.com/api/library/download/001606 (login) |
| BN3D-001605 | Perro rompiendo el vidrio, un modelo AMS |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/perro-rompiendo-el-vidrio-un-modelo-ams__BN3D-001605.jpg | https://blacknet3d.com/api/library/download/001605 (login) |
| BN3D-001598 | Derpy Tiger |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/derpy-tiger__BN3D-001598.jpg | https://blacknet3d.com/api/library/download/001598 (login) |
| BN3D-001531 | Jirafa celestial |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jirafa-celestial__BN3D-001531.jpg | https://blacknet3d.com/api/library/download/001531 (login) |
| BN3D-001525 | Ciervo 99 Noches en el Bosque |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ciervo-99-noches-en-el-bosque__BN3D-001525.jpg | https://blacknet3d.com/api/library/download/001525 (login) |
| BN3D-001522 | Caballo virtuoso |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caballo-virtuoso__BN3D-001522.jpg | https://blacknet3d.com/api/library/download/001522 (login) |
| BN3D-001500 | Nyan Cat multicolor por partes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/nyan-cat-multicolor-por-partes__BN3D-001500.jpg | https://blacknet3d.com/api/library/download/001500 (login) |
| BN3D-001495 | Dragón Canelloni articulado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dragon-canelloni-articulado__BN3D-001495.jpg | https://blacknet3d.com/api/library/download/001495 (login) |
| BN3D-001370 | Lámpara de mesa perro mecha |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-perro-mecha__BN3D-001370.jpg | https://blacknet3d.com/api/library/download/001370 (login) |
| BN3D-001343 | Cola de sirena flexible dragón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cola-de-sirena-flexible-dragon__BN3D-001343.jpg | https://blacknet3d.com/api/library/download/001343 (login) |
| BN3D-001075 | Bowl para gato |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bowl-para-gato__BN3D-001075.jpg | https://blacknet3d.com/api/library/download/001075 (login) |
| BN3D-001072 | Clicker de caballo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/clicker-de-caballo__BN3D-001072.jpg | https://blacknet3d.com/api/library/download/001072 (login) |
| BN3D-001057 | Bolso con cabeza de gato |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bolso-con-cabeza-de-gato__BN3D-001057.jpg | https://blacknet3d.com/api/library/download/001057 (login) |
| BN3D-001044 | Puzzle Vaca Montessori |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/puzzle-vaca-montessori__BN3D-001044.jpg | https://blacknet3d.com/api/library/download/001044 (login) |
| BN3D-001043 | Puzzle de jirafa Montessori |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/puzzle-de-jirafa-montessori__BN3D-001043.jpg | https://blacknet3d.com/api/library/download/001043 (login) |
| BN3D-001041 | Oso rompecabezas Montessori |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/oso-rompecabezas-montessori__BN3D-001041.jpg | https://blacknet3d.com/api/library/download/001041 (login) |
| BN3D-001040 | Puzzle de caballo Montessori |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/puzzle-de-caballo-montessori__BN3D-001040.jpg | https://blacknet3d.com/api/library/download/001040 (login) |
| BN3D-001039 | Puzzle dragón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/puzzle-dragon__BN3D-001039.jpg | https://blacknet3d.com/api/library/download/001039 (login) |
| BN3D-001035 | Elefante rompecabezas Montessori |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/elefante-rompecabezas-montessori__BN3D-001035.jpg | https://blacknet3d.com/api/library/download/001035 (login) |
| BN3D-001031 | Loki gato casco v2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/loki-gato-casco-v2__BN3D-001031.jpg | https://blacknet3d.com/api/library/download/001031 (login) |
| BN3D-000627 | Crow Flexi Multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/crow-flexi-multicolor__BN3D-000627.jpg | https://blacknet3d.com/api/library/download/000627 (login) |
| BN3D-000614 | Wolf — No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/wolf-no-ams-minecraft__BN3D-000614.jpg | https://blacknet3d.com/api/library/download/000614 (login) |
| BN3D-000613 | Cow — No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/cow-no-ams-minecraft__BN3D-000613.jpg | https://blacknet3d.com/api/library/download/000613 (login) |
| BN3D-000354 | Llavero Llama Clicker |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llama-clicker__BN3D-000354.jpg | https://blacknet3d.com/api/library/download/000354 (login) |
| BN3D-000318 | Llavero Dragón Luna con cartel "Paid by the Hour" |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dragon-moon__BN3D-000318.jpg | https://blacknet3d.com/api/library/download/000318 (login) |
| BN3D-000302 | Flexy Langosta |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-singlecolor-profile-lobster__BN3D-000302.jpg | https://blacknet3d.com/api/library/download/000302 (login) |
| BN3D-000298 | Patito Charm Puffy |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/duck-charm-puffy__BN3D-000298.jpg | https://blacknet3d.com/api/library/download/000298 (login) |
| BN3D-000253 | Mini figuras de nutria + llavero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cute-otter__BN3D-000253.jpg | https://blacknet3d.com/api/library/download/000253 (login) |
| BN3D-000251 | Llavero de Zorro Cute |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cute-fox__BN3D-000251.jpg | https://blacknet3d.com/api/library/download/000251 (login) |
| BN3D-000250 | Llavero León Tierno |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cute-lion__BN3D-000250.jpg | https://blacknet3d.com/api/library/download/000250 (login) |
| BN3D-000146 | Flexy FlexiSTL Horse |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-flexistl-horse__BN3D-000146.jpg | https://blacknet3d.com/api/library/download/000146 (login) |

### personajes (91)

#### Commercialisable candidates: To verify (65)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004389 | Michonne |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/michonne__BN3D-004389.jpg | https://blacknet3d.com/api/library/download/004389 (login) |
| BN3D-004369 | El Pingüino |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/el-pinguino__BN3D-004369.jpg | https://blacknet3d.com/api/library/download/004369 (login) |
| BN3D-004295 | Harley Quinn — No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/harley-quinn-no-ams__BN3D-004295.jpg | https://blacknet3d.com/api/library/download/004295 (login) |
| BN3D-004246 | Chun-Li |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/chun-li__BN3D-004246.jpg | https://blacknet3d.com/api/library/download/004246 (login) |
| BN3D-004122 | Varitas Mágicas Giratorias – Las Tortugas Ninja |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varitas-magicas-giratorias-las-tortugas-ninja__BN3D-004122.jpg | https://blacknet3d.com/api/library/download/004122 (login) |
| BN3D-004024 | Krilin Kienzan |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/krilin-kienzan__BN3D-004024.jpg | https://blacknet3d.com/api/library/download/004024 (login) |
| BN3D-004018 | Cammy NSFW |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/cammy-nsfw__BN3D-004018.jpg | https://blacknet3d.com/api/library/download/004018 (login) |
| BN3D-003996 | Gustavo Fring |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/gustavo-fring__BN3D-003996.jpg | https://blacknet3d.com/api/library/download/003996 (login) |
| BN3D-003959 | Kratos |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/kratos__BN3D-003959.jpg | https://blacknet3d.com/api/library/download/003959 (login) |
| BN3D-003735 | Nunchakus de Michelangelo |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/nunchakus-de-michelangelo__BN3D-003735.jpg | https://blacknet3d.com/api/library/download/003735 (login) |
| BN3D-003707 | Leon |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/leon__BN3D-003707.jpg | https://blacknet3d.com/api/library/download/003707 (login) |
| BN3D-003702 | Pato Lucas Boxeador Multiparte | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/pato-lucas-boxeador-multiparte__BN3D-003702.jpg | https://blacknet3d.com/api/library/download/003702 (login) |
| BN3D-003668 | Leo fan art No AMS multiparts Leonardo | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/leo-fan-art-no-ams-multiparts-leonardo__BN3D-003668.jpg | https://blacknet3d.com/api/library/download/003668 (login) |
| BN3D-003666 | Sung Jin Woo |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/sung-jin-woo__BN3D-003666.jpg | https://blacknet3d.com/api/library/download/003666 (login) |
| BN3D-003652 | Vegetto |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/vegetto__BN3D-003652.jpg | https://blacknet3d.com/api/library/download/003652 (login) |
| BN3D-003607 | Jack Skellington tamaño real de Navidad |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/jack-skellington-tamano-real-de-navidad__BN3D-003607.jpg | https://blacknet3d.com/api/library/download/003607 (login) |
| BN3D-003565 | Majin Boo |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/majin-boo__BN3D-003565.jpg | https://blacknet3d.com/api/library/download/003565 (login) |
| BN3D-003489 | Bay de Nikke |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/bay-de-nikke__BN3D-003489.jpg | https://blacknet3d.com/api/library/download/003489 (login) |
| BN3D-003445 | Seiya y Pegaso |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/seiya-y-pegaso__BN3D-003445.jpg | https://blacknet3d.com/api/library/download/003445 (login) |
| BN3D-003414 | Gotenks |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/gotenks__BN3D-003414.jpg | https://blacknet3d.com/api/library/download/003414 (login) |
| BN3D-003242 | Dragón Blanco de Ojos Azules |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/dragon-blanco-de-ojos-azules__BN3D-003242.jpg | https://blacknet3d.com/api/library/download/003242 (login) |
| BN3D-003237 | Jill Valentine |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/jill-valentine__BN3D-003237.jpg | https://blacknet3d.com/api/library/download/003237 (login) |
| BN3D-003236 | Figura de Naruko |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/figura-de-naruko__BN3D-003236.jpg | https://blacknet3d.com/api/library/download/003236 (login) |
| BN3D-003211 | Baraka Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/baraka-chibi__BN3D-003211.jpg | https://blacknet3d.com/api/library/download/003211 (login) |
| BN3D-002915 | Roronoa Zoro |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/roronoa-zoro__BN3D-002915.jpg | https://blacknet3d.com/api/library/download/002915 (login) |
| BN3D-002852 | Figurina de Loc Dog de la película Don’t Be a Menace to South Central While Drinking Your Juice in the Hood |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/figurina-de-loc-dog-de-la-pelicula-dont-be-a-menace-to-south-central-while-drinking-your-juice-in-the-hood__BN3D-002852.jpg | https://blacknet3d.com/api/library/download/002852 (login) |
| BN3D-002763 | Perfect Cell |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/perfect-cell__BN3D-002763.jpg | https://blacknet3d.com/api/library/download/002763 (login) |
| BN3D-002632 | Woody — Sin AMS — Toy Story | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/woody-sin-ams-toy-story__BN3D-002632.jpg | https://blacknet3d.com/api/library/download/002632 (login) |
| BN3D-002574 | Elroy de Los Supersónicos |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/elroy-de-los-supersonicos__BN3D-002574.jpg | https://blacknet3d.com/api/library/download/002574 (login) |
| BN3D-002556 | Felix el Gato |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/felix-el-gato__BN3D-002556.jpg | https://blacknet3d.com/api/library/download/002556 (login) |
| BN3D-002554 | Capitán América |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/capitan-america__BN3D-002554.jpg | https://blacknet3d.com/api/library/download/002554 (login) |
| BN3D-002543 | Sylvester Cat Black Ralph Lauren CWP |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/sylvester-cat-black-ralph-lauren-cwp__BN3D-002543.jpg | https://blacknet3d.com/api/library/download/002543 (login) |
| BN3D-002513 | Diorama de Freezer Chibis |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/diorama-de-freezer-chibis__BN3D-002513.jpg | https://blacknet3d.com/api/library/download/002513 (login) |
| BN3D-002383 | Trunks |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/trunks__BN3D-002383.jpg | https://blacknet3d.com/api/library/download/002383 (login) |
| BN3D-002368 | Deadpool, Manopla Infinita |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/deadpool-manopla-infinita__BN3D-002368.jpg | https://blacknet3d.com/api/library/download/002368 (login) |
| BN3D-002206 | Sheriff Woody de Toy Story |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/sheriff-woody-de-toy-story__BN3D-002206.jpg | https://blacknet3d.com/api/library/download/002206 (login) |
| BN3D-002183 | Freezer Forma Final |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/freezer-forma-final__BN3D-002183.jpg | https://blacknet3d.com/api/library/download/002183 (login) |
| BN3D-002175 | Whis |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/whis__BN3D-002175.jpg | https://blacknet3d.com/api/library/download/002175 (login) |
| BN3D-002174 | Uranai Baba |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/uranai-baba__BN3D-002174.jpg | https://blacknet3d.com/api/library/download/002174 (login) |
| BN3D-002145 | Peach palomera |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/peach-palomera__BN3D-002145.jpg | https://blacknet3d.com/api/library/download/002145 (login) |
| BN3D-002107 | Jessie |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/jessie__BN3D-002107.jpg | https://blacknet3d.com/api/library/download/002107 (login) |
| BN3D-002098 | Roger Rabbit de Toontown romántico No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/roger-rabbit-de-toontown-romantico-no-ams__BN3D-002098.jpg | https://blacknet3d.com/api/library/download/002098 (login) |
| BN3D-002096 | Tweety Urban Vibes |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tweety-urban-vibes__BN3D-002096.jpg | https://blacknet3d.com/api/library/download/002096 (login) |
| BN3D-002080 | Roberto Hongo de Captain Tsubasa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/roberto-hongo-de-captain-tsubasa__BN3D-002080.jpg | https://blacknet3d.com/api/library/download/002080 (login) |
| BN3D-001825 | Hitmonlee Pokémon articulado, fidget y llavero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/hitmonlee-pokemon-articulado-fidget-y-llavero__BN3D-001825.jpg | https://blacknet3d.com/api/library/download/001825 (login) |
| BN3D-001823 | Bonnie el Conejo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bonnie-el-conejo__BN3D-001823.jpg | https://blacknet3d.com/api/library/download/001823 (login) |
| BN3D-001820 | Noob Saibot fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/noob-saibot-fan-art-no-ams-multiparts__BN3D-001820.jpg | https://blacknet3d.com/api/library/download/001820 (login) |
| BN3D-001739 | Harley Quinn: la reina del caos, edición sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/harley-quinn-la-reina-del-caos-edicion-sin-ams__BN3D-001739.jpg | https://blacknet3d.com/api/library/download/001739 (login) |
| BN3D-001733 | Roger Rabbit |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/roger-rabbit__BN3D-001733.jpg | https://blacknet3d.com/api/library/download/001733 (login) |
| BN3D-001647 | Minnie |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/minnie__BN3D-001647.jpg | https://blacknet3d.com/api/library/download/001647 (login) |
| BN3D-001644 | Figuras de abeja de Spyro the Dragon y Sparx |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/figuras-de-abeja-de-spyro-the-dragon-y-sparx__BN3D-001644.jpg | https://blacknet3d.com/api/library/download/001644 (login) |
| BN3D-001576 | Sally |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sally__BN3D-001576.jpg | https://blacknet3d.com/api/library/download/001576 (login) |
| BN3D-001475 | Lola Bunny |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lola-bunny__BN3D-001475.jpg | https://blacknet3d.com/api/library/download/001475 (login) |
| BN3D-001464 | Wonder Woman |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/wonder-woman__BN3D-001464.jpg | https://blacknet3d.com/api/library/download/001464 (login) |
| BN3D-001435 | Vegetto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vegetto__BN3D-001435.jpg | https://blacknet3d.com/api/library/download/001435 (login) |
| BN3D-001411 | Jinx Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jinx-chibi__BN3D-001411.jpg | https://blacknet3d.com/api/library/download/001411 (login) |
| BN3D-001404 | Sanji Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sanji-chibi__BN3D-001404.jpg | https://blacknet3d.com/api/library/download/001404 (login) |
| BN3D-001389 | Tanuki — Chibi Yagami Light |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tanuki-chibi-yagami-light__BN3D-001389.jpg | https://blacknet3d.com/api/library/download/001389 (login) |
| BN3D-001353 | Gwen, mujer araña |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gwen-mujer-arana__BN3D-001353.jpg | https://blacknet3d.com/api/library/download/001353 (login) |
| BN3D-001336 | Sub-Zero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sub-zero__BN3D-001336.jpg | https://blacknet3d.com/api/library/download/001336 (login) |
| BN3D-001331 | Stormtrooper escala 100% |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/stormtrooper-escala-100__BN3D-001331.jpg | https://blacknet3d.com/api/library/download/001331 (login) |
| BN3D-001248 | Nezuko tejida |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/nezuko-tejida__BN3D-001248.jpg | https://blacknet3d.com/api/library/download/001248 (login) |
| BN3D-001173 | Ikki de Fênix — Cavaleiros do Zodíaco |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ikki-de-fenix-cavaleiros-do-zodiaco__BN3D-001173.jpg | https://blacknet3d.com/api/library/download/001173 (login) |
| BN3D-001161 | Inspector Gadget |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/inspector-gadget__BN3D-001161.jpg | https://blacknet3d.com/api/library/download/001161 (login) |
| BN3D-001058 | Soporte para control de Snorlax |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-control-de-snorlax__BN3D-001058.jpg | https://blacknet3d.com/api/library/download/001058 (login) |

#### Not commercialisable: protected brand (26)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004433 | Kid Buu fan art No AMS multipiezas | yes | No | https://blacknet3d.com/wp-content/uploads/2026/12/kid-buu-fan-art-no-ams-multipiezas__BN3D-004433.jpg | https://blacknet3d.com/api/library/download/004433 (login) |
| BN3D-004379 | Luffy Gear 2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/luffy-gear-2__BN3D-004379.jpg | https://blacknet3d.com/api/library/download/004379 (login) |
| BN3D-004372 | Monkey D. Luffy en el tercer gear |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/monkey-d-luffy-en-el-tercer-gear__BN3D-004372.jpg | https://blacknet3d.com/api/library/download/004372 (login) |
| BN3D-004276 | Jedi Mickey |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/jedi-mickey__BN3D-004276.jpg | https://blacknet3d.com/api/library/download/004276 (login) |
| BN3D-003944 | Dragon Ball Affe |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/dragon-ball-affe__BN3D-003944.jpg | https://blacknet3d.com/api/library/download/003944 (login) |
| BN3D-003930 | Lucia de GTA 6 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/lucia-de-gta-6__BN3D-003930.jpg | https://blacknet3d.com/api/library/download/003930 (login) |
| BN3D-003704 | Gohan Tanuki Soportado |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/gohan-tanuki-soportado__BN3D-003704.jpg | https://blacknet3d.com/api/library/download/003704 (login) |
| BN3D-003519 | One Piece Nami |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/one-piece-nami__BN3D-003519.jpg | https://blacknet3d.com/api/library/download/003519 (login) |
| BN3D-003512 | Luffy |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/luffy__BN3D-003512.jpg | https://blacknet3d.com/api/library/download/003512 (login) |
| BN3D-003437 | Super Vegeta |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/super-vegeta__BN3D-003437.jpg | https://blacknet3d.com/api/library/download/003437 (login) |
| BN3D-003317 | Stitch Halloween 60 mm |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/stitch-halloween-60-mm__BN3D-003317.jpg | https://blacknet3d.com/api/library/download/003317 (login) |
| BN3D-003252 | Ryuma de One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/ryuma-de-one-piece__BN3D-003252.jpg | https://blacknet3d.com/api/library/download/003252 (login) |
| BN3D-003169 | Mario Bros policía versión multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/09/mario-bros-policia-version-multipartes__BN3D-003169.jpg | https://blacknet3d.com/api/library/download/003169 (login) |
| BN3D-003016 | Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/batman__BN3D-003016.jpg | https://blacknet3d.com/api/library/download/003016 (login) |
| BN3D-002943 | Kefla de Dragon Ball Super |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/kefla-de-dragon-ball-super__BN3D-002943.jpg | https://blacknet3d.com/api/library/download/002943 (login) |
| BN3D-002942 | Goku SSJ4 multicolor | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/goku-ssj4-multicolor__BN3D-002942.jpg | https://blacknet3d.com/api/library/download/002942 (login) |
| BN3D-002216 | Gwen Ghost Spider |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/gwen-ghost-spider__BN3D-002216.jpg | https://blacknet3d.com/api/library/download/002216 (login) |
| BN3D-002180 | Vegeta SSJ3 Daima |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/vegeta-ssj3-daima__BN3D-002180.jpg | https://blacknet3d.com/api/library/download/002180 (login) |
| BN3D-002179 | Gohan Super Saiyan 2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/gohan-super-saiyan-2__BN3D-002179.jpg | https://blacknet3d.com/api/library/download/002179 (login) |
| BN3D-002142 | Spiderman Neo Venom Edition |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/spiderman-neo-venom-edition__BN3D-002142.jpg | https://blacknet3d.com/api/library/download/002142 (login) |
| BN3D-002049 | One Piece — Luffy — Figuras Chibi Land |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/one-piece-luffy-figuras-chibi-land__BN3D-002049.jpg | https://blacknet3d.com/api/library/download/002049 (login) |
| BN3D-001415 | Luffy Gear 5 Nika Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/luffy-gear-5-nika-chibi__BN3D-001415.jpg | https://blacknet3d.com/api/library/download/001415 (login) |
| BN3D-001363 | Luffy a tamaño real |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/luffy-a-tamano-real__BN3D-001363.jpg | https://blacknet3d.com/api/library/download/001363 (login) |
| BN3D-001350 | Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/batman__BN3D-001350.jpg | https://blacknet3d.com/api/library/download/001350 (login) |
| BN3D-001332 | Luffy Kid multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/luffy-kid-multipart__BN3D-001332.jpg | https://blacknet3d.com/api/library/download/001332 (login) |
| BN3D-001247 | Luffy Moon Lámpara Flexi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/luffy-moon-lampara-flexi__BN3D-001247.jpg | https://blacknet3d.com/api/library/download/001247 (login) |

### utilidad (85)

#### Commercialisable candidates: To verify (80)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003272 | Porta lápices con neumáticos de F1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/porta-lapices-con-neumaticos-de-f1__BN3D-003272.jpg | https://blacknet3d.com/api/library/download/003272 (login) |
| BN3D-002752 | Caja reversible Bluey azul juguete |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/caja-reversible-bluey-azul-juguete__BN3D-002752.jpg | https://blacknet3d.com/api/library/download/002752 (login) |
| BN3D-002457 | Caja de luz de Katsuki Bakugo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/caja-de-luz-de-katsuki-bakugo__BN3D-002457.jpg | https://blacknet3d.com/api/library/download/002457 (login) |
| BN3D-002232 | Caja de figuritas Fifa World Cup 2026 Slider |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/caja-de-figuritas-fifa-world-cup-2026-slider__BN3D-002232.jpg | https://blacknet3d.com/api/library/download/002232 (login) |
| BN3D-001623 | Estatua de Snape con soporte previo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/estatua-de-snape-con-soporte-previo__BN3D-001623.jpg | https://blacknet3d.com/api/library/download/001623 (login) |
| BN3D-000983 | Organizador de escritorio tipo 16 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-escritorio-tipo-16__BN3D-000983.jpg | https://blacknet3d.com/api/library/download/000983 (login) |
| BN3D-000981 | Soporte para toallas de papel estilo 1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-toallas-de-papel-estilo-1__BN3D-000981.jpg | https://blacknet3d.com/api/library/download/000981 (login) |
| BN3D-000979 | Caja para mazo con un cráneo secreto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caja-para-mazo-con-un-craneo-secreto__BN3D-000979.jpg | https://blacknet3d.com/api/library/download/000979 (login) |
| BN3D-000974 | Organizador de escritorio giratorio |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-escritorio-giratorio__BN3D-000974.jpg | https://blacknet3d.com/api/library/download/000974 (login) |
| BN3D-000971 | Eyekeep Cofre Caja para mazo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/eyekeep-cofre-caja-para-mazo__BN3D-000971.jpg | https://blacknet3d.com/api/library/download/000971 (login) |
| BN3D-000970 | Contenedor porta caramelos de bruja y gatito |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/contenedor-porta-caramelos-de-bruja-y-gatito__BN3D-000970.jpg | https://blacknet3d.com/api/library/download/000970 (login) |
| BN3D-000969 | Organizador de escritorio Poly-Desk |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-escritorio-poly-desk__BN3D-000969.jpg | https://blacknet3d.com/api/library/download/000969 (login) |
| BN3D-000968 | Soporte para bolígrafos Mellow |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-boligrafos-mellow__BN3D-000968.jpg | https://blacknet3d.com/api/library/download/000968 (login) |
| BN3D-000966 | Soporte para Post-it NoteNest |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-post-it-notenest__BN3D-000966.jpg | https://blacknet3d.com/api/library/download/000966 (login) |
| BN3D-000965 | Caja de accesorios SleekNest |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caja-de-accesorios-sleeknest__BN3D-000965.jpg | https://blacknet3d.com/api/library/download/000965 (login) |
| BN3D-000962 | Organizador de escritorio v2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-escritorio-v2__BN3D-000962.jpg | https://blacknet3d.com/api/library/download/000962 (login) |
| BN3D-000961 | Soporte para cuaderno arqueado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-cuaderno-arqueado__BN3D-000961.jpg | https://blacknet3d.com/api/library/download/000961 (login) |
| BN3D-000960 | Bandeja elevada para gafas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bandeja-elevada-para-gafas__BN3D-000960.jpg | https://blacknet3d.com/api/library/download/000960 (login) |
| BN3D-000959 | Organizador de tocón de árbol |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-tocon-de-arbol__BN3D-000959.jpg | https://blacknet3d.com/api/library/download/000959 (login) |
| BN3D-000958 | Organizador de escritorio |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-escritorio__BN3D-000958.jpg | https://blacknet3d.com/api/library/download/000958 (login) |
| BN3D-000957 | Organizador de escritorio tipo 15 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-escritorio-tipo-15__BN3D-000957.jpg | https://blacknet3d.com/api/library/download/000957 (login) |
| BN3D-000956 | Mini soporte para pantalla Hexo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mini-soporte-para-pantalla-hexo__BN3D-000956.jpg | https://blacknet3d.com/api/library/download/000956 (login) |
| BN3D-000954 | Organizador moderno acanalado para hisopos y discos de algodón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-moderno-acanalado-para-hisopos-y-discos-de-algodon__BN3D-000954.jpg | https://blacknet3d.com/api/library/download/000954 (login) |
| BN3D-000952 | Soporte souvenir para oficina |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-souvenir-para-oficina__BN3D-000952.jpg | https://blacknet3d.com/api/library/download/000952 (login) |
| BN3D-000949 | Organizador modular de escritorio Tipo 11 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-modular-de-escritorio-tipo-11__BN3D-000949.jpg | https://blacknet3d.com/api/library/download/000949 (login) |
| BN3D-000948 | Caja de joyería con puerta plegable y 8 placas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caja-de-joyeria-con-puerta-plegable-y-8-placas__BN3D-000948.jpg | https://blacknet3d.com/api/library/download/000948 (login) |
| BN3D-000946 | Organizador de escritorio Japandi moderno (2 versiones, NO-AMS) |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-escritorio-japandi-moderno-2-versiones-no-ams__BN3D-000946.jpg | https://blacknet3d.com/api/library/download/000946 (login) |
| BN3D-000944 | Organizador de maquillaje |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-maquillaje__BN3D-000944.jpg | https://blacknet3d.com/api/library/download/000944 (login) |
| BN3D-000942 | Soporte para jabón V2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-jabon-v2__BN3D-000942.jpg | https://blacknet3d.com/api/library/download/000942 (login) |
| BN3D-000941 | Soporte para cepillos de dientes doble |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-cepillos-de-dientes-doble__BN3D-000941.jpg | https://blacknet3d.com/api/library/download/000941 (login) |
| BN3D-000940 | Caja de pañuelos inflada rectangular |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caja-de-panuelos-inflada-rectangular__BN3D-000940.jpg | https://blacknet3d.com/api/library/download/000940 (login) |
| BN3D-000938 | Porta lápices de contenedor de envío |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/porta-lapices-de-contenedor-de-envio__BN3D-000938.jpg | https://blacknet3d.com/api/library/download/000938 (login) |
| BN3D-000937 | Estuche deslizante para bolígrafo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/estuche-deslizante-para-boligrafo__BN3D-000937.jpg | https://blacknet3d.com/api/library/download/000937 (login) |
| BN3D-000936 | Soporte multifunción Leaf Touch |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-multifuncion-leaf-touch__BN3D-000936.jpg | https://blacknet3d.com/api/library/download/000936 (login) |
| BN3D-000935 | Caja con tapa origami |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caja-con-tapa-origami__BN3D-000935.jpg | https://blacknet3d.com/api/library/download/000935 (login) |
| BN3D-000933 | Organizador de joyas y maquillaje Rattan Glow |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-joyas-y-maquillaje-rattan-glow__BN3D-000933.jpg | https://blacknet3d.com/api/library/download/000933 (login) |
| BN3D-000932 | Pretty Pillars organizador de joyas y maquillaje |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pretty-pillars-organizador-de-joyas-y-maquillaje__BN3D-000932.jpg | https://blacknet3d.com/api/library/download/000932 (login) |
| BN3D-000931 | Organizador de joyas y maquillaje Dazzle Keep |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-joyas-y-maquillaje-dazzle-keep__BN3D-000931.jpg | https://blacknet3d.com/api/library/download/000931 (login) |
| BN3D-000928 | Soporte para controles de TV (base grande) |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-controles-de-tv-base-grande__BN3D-000928.jpg | https://blacknet3d.com/api/library/download/000928 (login) |
| BN3D-000925 | Organizador modular de escritorio tipo 10 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-modular-de-escritorio-tipo-10__BN3D-000925.jpg | https://blacknet3d.com/api/library/download/000925 (login) |
| BN3D-000923 | Caja de almacenamiento de llantas y aros 3 en 1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caja-de-almacenamiento-de-llantas-y-aros-3-en-1__BN3D-000923.jpg | https://blacknet3d.com/api/library/download/000923 (login) |
| BN3D-000922 | Caja con forma de concha marina (Snap) |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caja-con-forma-de-concha-marina-snap__BN3D-000922.jpg | https://blacknet3d.com/api/library/download/000922 (login) |
| BN3D-000920 | Organizador modular de escritorio y set de papelería |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-modular-de-escritorio-y-set-de-papeleria__BN3D-000920.jpg | https://blacknet3d.com/api/library/download/000920 (login) |
| BN3D-000915 | Organizador de discos de algodón y hisopos MILIA |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-discos-de-algodon-y-hisopos-milia__BN3D-000915.jpg | https://blacknet3d.com/api/library/download/000915 (login) |
| BN3D-000914 | Organizador de escritorio sin patas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-escritorio-sin-patas__BN3D-000914.jpg | https://blacknet3d.com/api/library/download/000914 (login) |
| BN3D-000913 | Porta bolígrafos corazón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/porta-boligrafos-corazon__BN3D-000913.jpg | https://blacknet3d.com/api/library/download/000913 (login) |
| BN3D-000912 | Organizador y soporte para coleteros en forma de cactus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-y-soporte-para-coleteros-en-forma-de-cactus__BN3D-000912.jpg | https://blacknet3d.com/api/library/download/000912 (login) |
| BN3D-000911 | case RTU |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/case-rtu__BN3D-000911.jpg | https://blacknet3d.com/api/library/download/000911 (login) |
| BN3D-000909 | Caja de escritorio lógica A |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/caja-de-escritorio-logica-a__BN3D-000909.jpg | https://blacknet3d.com/api/library/download/000909 (login) |
| BN3D-000907 | Soporte para café a prueba de derrames ForgeCore |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-cafe-a-prueba-de-derrames-forgecore__BN3D-000907.jpg | https://blacknet3d.com/api/library/download/000907 (login) |
| BN3D-000902 | Bandeja hexagonal kumiko |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bandeja-hexagonal-kumiko__BN3D-000902.jpg | https://blacknet3d.com/api/library/download/000902 (login) |
| BN3D-000898 | Soporte de trama de arcilla |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-de-trama-de-arcilla__BN3D-000898.jpg | https://blacknet3d.com/api/library/download/000898 (login) |
| BN3D-000897 | Eye Tree Tray |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/eye-tree-tray__BN3D-000897.jpg | https://blacknet3d.com/api/library/download/000897 (login) |
| BN3D-000896 | Dreamscape Tray |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dreamscape-tray__BN3D-000896.jpg | https://blacknet3d.com/api/library/download/000896 (login) |
| BN3D-000893 | Bandeja festiva de astas de ciervo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bandeja-festiva-de-astas-de-ciervo__BN3D-000893.jpg | https://blacknet3d.com/api/library/download/000893 (login) |
| BN3D-000892 | Soporte para Ginkgo Grove |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-ginkgo-grove__BN3D-000892.jpg | https://blacknet3d.com/api/library/download/000892 (login) |
| BN3D-000891 | Soporte para jabón de rana |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-jabon-de-rana__BN3D-000891.jpg | https://blacknet3d.com/api/library/download/000891 (login) |
| BN3D-000890 | Torre modular de almacenamiento organizador con dos cajas con etiqueta |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/torre-modular-de-almacenamiento-organizador-con-dos-cajas-con-etiqueta__BN3D-000890.jpg | https://blacknet3d.com/api/library/download/000890 (login) |
| BN3D-000889 | Soporte para bolígrafo con guante de boxeo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-boligrafo-con-guante-de-boxeo__BN3D-000889.jpg | https://blacknet3d.com/api/library/download/000889 (login) |
| BN3D-000674 | Deep Diver Phone Holder |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/deep-diver-phone-holder__BN3D-000674.jpg | https://blacknet3d.com/api/library/download/000674 (login) |
| BN3D-000673 | At the Beach Phone Holder |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/at-the-beach-phone-holder__BN3D-000673.jpg | https://blacknet3d.com/api/library/download/000673 (login) |
| BN3D-000672 | Switchable Console Holder Arcade |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/switchable-console-holder-arcade__BN3D-000672.jpg | https://blacknet3d.com/api/library/download/000672 (login) |
| BN3D-000671 | Android Hand Phone Holder |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/android-hand-phone-holder__BN3D-000671.jpg | https://blacknet3d.com/api/library/download/000671 (login) |
| BN3D-000669 | Print in Place Phone Stand |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/print-in-place-phone-stand__BN3D-000669.jpg | https://blacknet3d.com/api/library/download/000669 (login) |
| BN3D-000668 | Polymaker MRRF Phone Holder |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/polymaker-mrrf-phone-holder__BN3D-000668.jpg | https://blacknet3d.com/api/library/download/000668 (login) |
| BN3D-000665 | N64 Switch 2 Tapa de dock |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/n64-switch-2-tapa-de-dock__BN3D-000665.jpg | https://blacknet3d.com/api/library/download/000665 (login) |
| BN3D-000660 | Love hearts headphones stand or ornament |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/love-hearts-headphones-stand-or-ornament__BN3D-000660.jpg | https://blacknet3d.com/api/library/download/000660 (login) |
| BN3D-000654 | King Cobra Headphone Holder |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/king-cobra-headphone-holder__BN3D-000654.jpg | https://blacknet3d.com/api/library/download/000654 (login) |
| BN3D-000650 | Headphone stand |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/headphone-stand__BN3D-000650.jpg | https://blacknet3d.com/api/library/download/000650 (login) |
| BN3D-000648 | Diorama Switch2 Stand, Furniture like Kallax |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/diorama-switch2-stand-furniture-like-kallax__BN3D-000648.jpg | https://blacknet3d.com/api/library/download/000648 (login) |
| BN3D-000645 | SOPORTE WOODY |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-woody__BN3D-000645.jpg | https://blacknet3d.com/api/library/download/000645 (login) |
| BN3D-000644 | SOPORTE SPAWN |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-spawn__BN3D-000644.jpg | https://blacknet3d.com/api/library/download/000644 (login) |
| BN3D-000308 | Llavero Demonio Encapuchado con Base |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/demon-base-key-stls__BN3D-000308.jpg | https://blacknet3d.com/api/library/download/000308 (login) |
| BN3D-000193 | Soporte de Consola Adventure Tropical |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/adventure-console-holder__BN3D-000193.jpg | https://blacknet3d.com/api/library/download/000193 (login) |
| BN3D-000189 | Organizador de Joyas y Maquillaje Gatito |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cute-kitty-jewelry-and-makeup-organizer__BN3D-000189.jpg | https://blacknet3d.com/api/library/download/000189 (login) |
| BN3D-000178 | Soporte para Taza Gato |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cat-cup-holder__BN3D-000178.jpg | https://blacknet3d.com/api/library/download/000178 (login) |
| BN3D-000177 | Soporte para Taza Conejo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bunny-cup-holder__BN3D-000177.jpg | https://blacknet3d.com/api/library/download/000177 (login) |
| BN3D-000175 | Soporte de Taza Rana |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/frog-cup-holder__BN3D-000175.jpg | https://blacknet3d.com/api/library/download/000175 (login) |
| BN3D-000173 | Soporte de Consola Fantasy |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/fantasy-console-holder__BN3D-000173.jpg | https://blacknet3d.com/api/library/download/000173 (login) |
| BN3D-000148 | Flexy Phoenix Stand Crystal Fire |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-factory-phoenix-stand-crystal-fire-3d-portugal__BN3D-000148.jpg | https://blacknet3d.com/api/library/download/000148 (login) |

#### Not commercialisable: protected brand (5)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002219 | Soporte para auriculares de GTA VI Vice City |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-auriculares-de-gta-vi-vice-city__BN3D-002219.jpg | https://blacknet3d.com/api/library/download/002219 (login) |
| BN3D-000978 | Porta lápices de Hello Kitty |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/porta-lapices-de-hello-kitty__BN3D-000978.jpg | https://blacknet3d.com/api/library/download/000978 (login) |
| BN3D-000901 | Bandeja de Hello Kitty |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/bandeja-de-hello-kitty__BN3D-000901.jpg | https://blacknet3d.com/api/library/download/000901 (login) |
| BN3D-000900 | Organizador de Hello Kitty |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-hello-kitty__BN3D-000900.jpg | https://blacknet3d.com/api/library/download/000900 (login) |
| BN3D-000659 | Harry potter headphone stand |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/harry-potter-headphone-stand__BN3D-000659.jpg | https://blacknet3d.com/api/library/download/000659 (login) |

### otros-modelos (81)

#### Commercialisable candidates: To verify (79)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002332 | Snoop Dogg |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/perro__BN3D-002332.jpg | https://blacknet3d.com/api/library/download/002332 (login) |
| BN3D-000982 | Candy Skull, Frankenstein Monster |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/candy-skull-frankenstein-monster__BN3D-000982.jpg | https://blacknet3d.com/api/library/download/000982 (login) |
| BN3D-000977 | alcancía de cerdito sin soportes multiparte | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/alcancia-de-cerdito-sin-soportes-multiparte__BN3D-000977.jpg | https://blacknet3d.com/api/library/download/000977 (login) |
| BN3D-000972 | Farmer's Crack — Alcancía de monedas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/farmer-s-crack-alcancia-de-monedas__BN3D-000972.jpg | https://blacknet3d.com/api/library/download/000972 (login) |
| BN3D-000967 | Dispensador de cinta Rolla con cuchilla impresa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dispensador-de-cinta-rolla-con-cuchilla-impresa__BN3D-000967.jpg | https://blacknet3d.com/api/library/download/000967 (login) |
| BN3D-000955 | Contenedor con forma de lápiz |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/contenedor-con-forma-de-lapiz__BN3D-000955.jpg | https://blacknet3d.com/api/library/download/000955 (login) |
| BN3D-000953 | Contenedores de bellota |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/contenedores-de-bellota__BN3D-000953.jpg | https://blacknet3d.com/api/library/download/000953 (login) |
| BN3D-000951 | Archivista de facturas y recibos |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/archivista-de-facturas-y-recibos__BN3D-000951.jpg | https://blacknet3d.com/api/library/download/000951 (login) |
| BN3D-000950 | Canasta multifuncional |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/canasta-multifuncional__BN3D-000950.jpg | https://blacknet3d.com/api/library/download/000950 (login) |
| BN3D-000943 | Dispensador de discos de algodón con tapa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dispensador-de-discos-de-algodon-con-tapa__BN3D-000943.jpg | https://blacknet3d.com/api/library/download/000943 (login) |
| BN3D-000924 | Modern Twist-Off Storage Container |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/modern-twist-off-storage-container__BN3D-000924.jpg | https://blacknet3d.com/api/library/download/000924 (login) |
| BN3D-000921 | cofre de madera viejo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cofre-de-madera-viejo__BN3D-000921.jpg | https://blacknet3d.com/api/library/download/000921 (login) |
| BN3D-000919 | Contenedor de pastillas de viaje |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/contenedor-de-pastillas-de-viaje__BN3D-000919.jpg | https://blacknet3d.com/api/library/download/000919 (login) |
| BN3D-000918 | Almacenamiento de bloques de construcción 4x2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/almacenamiento-de-bloques-de-construccion-4x2__BN3D-000918.jpg | https://blacknet3d.com/api/library/download/000918 (login) |
| BN3D-000916 | Estante de mesa SHELFIE |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/estante-de-mesa-shelfie__BN3D-000916.jpg | https://blacknet3d.com/api/library/download/000916 (login) |
| BN3D-000910 | Regal Portemonie |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/regal-portemonie__BN3D-000910.jpg | https://blacknet3d.com/api/library/download/000910 (login) |
| BN3D-000908 | Contenedor Petal Heart |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/contenedor-petal-heart__BN3D-000908.jpg | https://blacknet3d.com/api/library/download/000908 (login) |
| BN3D-000906 | Contenedor angular |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/contenedor-angular__BN3D-000906.jpg | https://blacknet3d.com/api/library/download/000906 (login) |
| BN3D-000905 | Portasapone v1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/portasapone-v1__BN3D-000905.jpg | https://blacknet3d.com/api/library/download/000905 (login) |
| BN3D-000904 | FAST |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/fast__BN3D-000904.jpg | https://blacknet3d.com/api/library/download/000904 (login) |
| BN3D-000903 | Bolso acolchado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bolso-acolchado__BN3D-000903.jpg | https://blacknet3d.com/api/library/download/000903 (login) |
| BN3D-000899 | Soportes de joyería Harmony |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soportes-de-joyeria-harmony__BN3D-000899.jpg | https://blacknet3d.com/api/library/download/000899 (login) |
| BN3D-000895 | Bolso tote con asa de cuerda |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bolso-tote-con-asa-de-cuerda__BN3D-000895.jpg | https://blacknet3d.com/api/library/download/000895 (login) |
| BN3D-000894 | Bowl para pez |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bowl-para-pez__BN3D-000894.jpg | https://blacknet3d.com/api/library/download/000894 (login) |
| BN3D-000868 | Calma Table Lampt |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/calma-table-lampt__BN3D-000868.jpg | https://blacknet3d.com/api/library/download/000868 (login) |
| BN3D-000857 | Luz de pared de autobús de camping |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/luz-de-pared-de-autobus-de-camping__BN3D-000857.jpg | https://blacknet3d.com/api/library/download/000857 (login) |
| BN3D-000854 | Calabazas y esqueletos para luces decorativas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/calabazas-y-esqueletos-para-luces-decorativas__BN3D-000854.jpg | https://blacknet3d.com/api/library/download/000854 (login) |
| BN3D-000851 | Crimson Wave Shade |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/crimson-wave-shade__BN3D-000851.jpg | https://blacknet3d.com/api/library/download/000851 (login) |
| BN3D-000825 | Luz de pared Pegasus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/luz-de-pared-pegasus__BN3D-000825.jpg | https://blacknet3d.com/api/library/download/000825 (login) |
| BN3D-000824 | Luz de pared Dream Fairy |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/luz-de-pared-dream-fairy__BN3D-000824.jpg | https://blacknet3d.com/api/library/download/000824 (login) |
| BN3D-000822 | Luz de pared con águila calva |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/luz-de-pared-con-aguila-calva__BN3D-000822.jpg | https://blacknet3d.com/api/library/download/000822 (login) |
| BN3D-000820 | Luz de pared Day Owl |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/luz-de-pared-day-owl__BN3D-000820.jpg | https://blacknet3d.com/api/library/download/000820 (login) |
| BN3D-000805 | Luz de pared con globo de exploración |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/luz-de-pared-con-globo-de-exploracion__BN3D-000805.jpg | https://blacknet3d.com/api/library/download/000805 (login) |
| BN3D-000797 | Kit de modelo a escala Challenger Hellcat |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/challenger-hellcat-scale-model-kit__BN3D-000797.jpg | https://blacknet3d.com/api/library/download/000797 (login) |
| BN3D-000796 | Speed Racer Mach 5 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/plakit-speedracer-mach5__BN3D-000796.jpg | https://blacknet3d.com/api/library/download/000796 (login) |
| BN3D-000791 | StanceGT |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/stancegt-2024-08-part2__BN3D-000791.jpg | https://blacknet3d.com/api/library/download/000791 (login) |
| BN3D-000790 | Carrera GT Final Sliced |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/carrera-gt-final-sliced-t-me__BN3D-000790.jpg | https://blacknet3d.com/api/library/download/000790 (login) |
| BN3D-000780 | Miura Widebody Tuned Model Kit Car |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/miura-widebody-tuned-model-kit-car20250717-1-ddbgl__BN3D-000780.jpg | https://blacknet3d.com/api/library/download/000780 (login) |
| BN3D-000777 | Auto deportivo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sport-car-3d-model__BN3D-000777.jpg | https://blacknet3d.com/api/library/download/000777 (login) |
| BN3D-000769 | Colección de llantas Tooned Cars (12 llantas) |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tooned-cars-wheel-collection-12-rims__BN3D-000769.jpg | https://blacknet3d.com/api/library/download/000769 (login) |
| BN3D-000766 | F40 Racecar escala 1:10 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/f40-racecar-110-scale__BN3D-000766.jpg | https://blacknet3d.com/api/library/download/000766 (login) |
| BN3D-000765 | Scooter Vespa Cafe Racer Piaggio 125 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/scooter-vespa-cafe-racer-piaggio-125__BN3D-000765.jpg | https://blacknet3d.com/api/library/download/000765 (login) |
| BN3D-000764 | 718 Spyder RS 60 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/718-spyder-rs-60__BN3D-000764.jpg | https://blacknet3d.com/api/library/download/000764 (login) |
| BN3D-000763 | Senna |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/senna-v1-1__BN3D-000763.jpg | https://blacknet3d.com/api/library/download/000763 (login) |
| BN3D-000762 | HOT ROAD V8 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/hot-road-v8__BN3D-000762.jpg | https://blacknet3d.com/api/library/download/000762 (login) |
| BN3D-000761 | Gol GTI |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gol-gti-2__BN3D-000761.jpg | https://blacknet3d.com/api/library/download/000761 (login) |
| BN3D-000760 | 32比例 (AMS) |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/32-ams__BN3D-000760.jpg | https://blacknet3d.com/api/library/download/000760 (login) |
| BN3D-000755 | Kamaz 43118 plataforma |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kamaz-43118-flatbed-2017-3d-model__BN3D-000755.jpg | https://blacknet3d.com/api/library/download/000755 (login) |
| BN3D-000747 | Camioneta histórica |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/historical-pickup-car-3d-model__BN3D-000747.jpg | https://blacknet3d.com/api/library/download/000747 (login) |
| BN3D-000738 | Mad Max: Último de los interceptores V8 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mad-max-last-of-the-v8-interceptors__BN3D-000738.jpg | https://blacknet3d.com/api/library/download/000738 (login) |
| BN3D-000737 | Ford Sierra RS Cosworth CMR |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gamemodels-ru-cmr-2005-ford-sierra-rs-cosworth__BN3D-000737.jpg | https://blacknet3d.com/api/library/download/000737 (login) |
| BN3D-000736 | Heavy Bike Low-poly |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/heavy-bike-3d-model-low-poly-3d-model__BN3D-000736.jpg | https://blacknet3d.com/api/library/download/000736 (login) |
| BN3D-000734 | Dodge Challenger SRT — Lowpoly |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dodge-challenger-srt-lowpoly-low-poly-3d-model__BN3D-000734.jpg | https://blacknet3d.com/api/library/download/000734 (login) |
| BN3D-000730 | Lincoln Continental |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lincoln-continental-1964-virtualvehicles__BN3D-000730.jpg | https://blacknet3d.com/api/library/download/000730 (login) |
| BN3D-000726 | Suzuki Jimny |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/suzuki-jimny-2019-virtualvehicles__BN3D-000726.jpg | https://blacknet3d.com/api/library/download/000726 (login) |
| BN3D-000716 | Mater Model t.me |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mater-model-t-me__BN3D-000716.jpg | https://blacknet3d.com/api/library/download/000716 (login) |
| BN3D-000714 | 005 73 cadillac eldorado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/005-73-cadillac-eldorado__BN3D-000714.jpg | https://blacknet3d.com/api/library/download/000714 (login) |
| BN3D-000710 | Gambit |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gambit__BN3D-000710.jpg | https://blacknet3d.com/api/library/download/000710 (login) |
| BN3D-000709 | 1 Splinter |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/1-splinter__BN3D-000709.jpg | https://blacknet3d.com/api/library/download/000709 (login) |
| BN3D-000707 | tmnt-display t.me |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tmnt-display-t-me__BN3D-000707.jpg | https://blacknet3d.com/api/library/download/000707 (login) |
| BN3D-000702 | 2 Raph Figure Both Sizes |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/2-raph-figure-both-sizes__BN3D-000702.jpg | https://blacknet3d.com/api/library/download/000702 (login) |
| BN3D-000695 | Thorio both sizes |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/thorio-both-sizes__BN3D-000695.jpg | https://blacknet3d.com/api/library/download/000695 (login) |
| BN3D-000689 | PLA N PA — Boney Bettle |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pla-n-pa-boney-bettle__BN3D-000689.jpg | https://blacknet3d.com/api/library/download/000689 (login) |
| BN3D-000686 | Petey Pirhana |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/petey-pirhana__BN3D-000686.jpg | https://blacknet3d.com/api/library/download/000686 (login) |
| BN3D-000680 | Basic Goomba |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/basic-goomba__BN3D-000680.jpg | https://blacknet3d.com/api/library/download/000680 (login) |
| BN3D-000633 | Peel Precision Mouse Grip |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/peel-precision-mouse-grip__BN3D-000633.jpg | https://blacknet3d.com/api/library/download/000633 (login) |
| BN3D-000422 | Pokédex — Pokémon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pokedex__BN3D-000422.jpg | https://blacknet3d.com/api/library/download/000422 (login) |
| BN3D-000375 | Arceus — Pokémon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/arceus__BN3D-000375.jpg | https://blacknet3d.com/api/library/download/000375 (login) |
| BN3D-000374 | Pokébola de Gyarados — Pokémon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gyarados__BN3D-000374.jpg | https://blacknet3d.com/api/library/download/000374 (login) |
| BN3D-000371 | Flexy Charmander — Pokémon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-charmeleon__BN3D-000371.jpg | https://blacknet3d.com/api/library/download/000371 (login) |
| BN3D-000369 | Pokébola de Ivysaur — Pokémon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ivysaur__BN3D-000369.jpg | https://blacknet3d.com/api/library/download/000369 (login) |
| BN3D-000368 | Lickitung — Pokémon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lickitung__BN3D-000368.jpg | https://blacknet3d.com/api/library/download/000368 (login) |
| BN3D-000366 | Meowth — Pokémon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/meowth__BN3D-000366.jpg | https://blacknet3d.com/api/library/download/000366 (login) |
| BN3D-000365 | Contenedor Oddish — Pokémon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/oddish-container__BN3D-000365.jpg | https://blacknet3d.com/api/library/download/000365 (login) |
| BN3D-000363 | Pokébola de Raikou — Pokémon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/raikou__BN3D-000363.jpg | https://blacknet3d.com/api/library/download/000363 (login) |
| BN3D-000362 | Pokébola de Blastoise — Pokémon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/blastoise__BN3D-000362.jpg | https://blacknet3d.com/api/library/download/000362 (login) |
| BN3D-000357 | Blastoise urbano — Pokémon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/urban-blastoise__BN3D-000357.jpg | https://blacknet3d.com/api/library/download/000357 (login) |
| BN3D-000237 | Llavero Gato Sphynx en Mochila Texturizada |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/stitched-sphynxa__BN3D-000237.jpg | https://blacknet3d.com/api/library/download/000237 (login) |
| BN3D-000144 | Flexy FlexiFactory Racing Tortoise |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-flexifactory-racing-tortoise__BN3D-000144.jpg | https://blacknet3d.com/api/library/download/000144 (login) |

#### Not commercialisable: protected brand (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000839 | Letrero LED PlayStation |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/letrero-led-playstation__BN3D-000839.jpg | https://blacknet3d.com/api/library/download/000839 (login) |
| BN3D-000703 | Mariolorian |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mariolorian__BN3D-000703.jpg | https://blacknet3d.com/api/library/download/000703 (login) |

### hogar (79)

#### Commercialisable candidates: To verify (79)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004413 | Soporte para papel higiénico |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/soporte-para-papel-higienico__BN3D-004413.jpg | https://blacknet3d.com/api/library/download/004413 (login) |
| BN3D-004387 | Soporte para vino con pistón |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/soporte-para-vino-con-piston__BN3D-004387.jpg | https://blacknet3d.com/api/library/download/004387 (login) |
| BN3D-004224 | Soporte para llaves Torre del Dragón |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-llaves-torre-del-dragon__BN3D-004224.jpg | https://blacknet3d.com/api/library/download/004224 (login) |
| BN3D-004223 | Soporte para llaves Launch Pad |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-llaves-launch-pad__BN3D-004223.jpg | https://blacknet3d.com/api/library/download/004223 (login) |
| BN3D-004222 | Portallaves Caja Gatito |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/portallaves-caja-gatito__BN3D-004222.jpg | https://blacknet3d.com/api/library/download/004222 (login) |
| BN3D-004221 | Soporte para llaves secreto espinoso |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-llaves-secreto-espinoso__BN3D-004221.jpg | https://blacknet3d.com/api/library/download/004221 (login) |
| BN3D-004041 | Soporte para tarta con mariposas |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-tarta-con-mariposas__BN3D-004041.jpg | https://blacknet3d.com/api/library/download/004041 (login) |
| BN3D-003978 | soporte para control táctico con logo |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-control-tactico-con-logo__BN3D-003978.jpg | https://blacknet3d.com/api/library/download/003978 (login) |
| BN3D-003975 | Soporte para control y headset de PS5 – Calavera cibernética |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-para-control-y-headset-de-ps5-calavera-cibernetica__BN3D-003975.jpg | https://blacknet3d.com/api/library/download/003975 (login) |
| BN3D-003964 | Soporte universal para teléfono y tablet para sillas de playa BeachShade Pro |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/soporte-universal-para-telefono-y-tablet-para-sillas-de-playa-beachshade-pro__BN3D-003964.jpg | https://blacknet3d.com/api/library/download/003964 (login) |
| BN3D-003745 | Portarrollos de papel higiénico (3 placas) v4 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/portarrollos-de-papel-higienico-3-placas-v4__BN3D-003745.jpg | https://blacknet3d.com/api/library/download/003745 (login) |
| BN3D-003678 | Soporte para caja de jugo con fantasma |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-caja-de-jugo-con-fantasma__BN3D-003678.jpg | https://blacknet3d.com/api/library/download/003678 (login) |
| BN3D-003646 | Soporte para auriculares y control estilo RPF1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-auriculares-y-control-estilo-rpf1__BN3D-003646.jpg | https://blacknet3d.com/api/library/download/003646 (login) |
| BN3D-003639 | Soporte para control Rock Solid |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-control-rock-solid__BN3D-003639.jpg | https://blacknet3d.com/api/library/download/003639 (login) |
| BN3D-003637 | Soporte para control Shadow |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-control-shadow__BN3D-003637.jpg | https://blacknet3d.com/api/library/download/003637 (login) |
| BN3D-003633 | Soporte para control Hornet |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-control-hornet__BN3D-003633.jpg | https://blacknet3d.com/api/library/download/003633 (login) |
| BN3D-003520 | Organizador de herramientas |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/organizador-de-herramientas__BN3D-003520.jpg | https://blacknet3d.com/api/library/download/003520 (login) |
| BN3D-003514 | soporte para teléfono rana |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-telefono-rana__BN3D-003514.jpg | https://blacknet3d.com/api/library/download/003514 (login) |
| BN3D-003486 | Portallaves Bamboo Buddy |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/portallaves-bamboo-buddy__BN3D-003486.jpg | https://blacknet3d.com/api/library/download/003486 (login) |
| BN3D-003424 | Soporte para control NES |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/soporte-para-control-nes__BN3D-003424.jpg | https://blacknet3d.com/api/library/download/003424 (login) |
| BN3D-003353 | Gory Giggles Soporte para caramelos |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/gory-giggles-soporte-para-caramelos__BN3D-003353.jpg | https://blacknet3d.com/api/library/download/003353 (login) |
| BN3D-003344 | Portavelas LED de momia |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/portavelas-led-de-momia__BN3D-003344.jpg | https://blacknet3d.com/api/library/download/003344 (login) |
| BN3D-003308 | Set de posavasos web |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/set-de-posavasos-web__BN3D-003308.jpg | https://blacknet3d.com/api/library/download/003308 (login) |
| BN3D-003269 | Organizador de tocador apilable con lazo rosa |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/organizador-de-tocador-apilable-con-lazo-rosa__BN3D-003269.jpg | https://blacknet3d.com/api/library/download/003269 (login) |
| BN3D-003268 | Organizador de joyas |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/organizador-de-joyas__BN3D-003268.jpg | https://blacknet3d.com/api/library/download/003268 (login) |
| BN3D-003260 | Porta vela de Pennywise |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/porta-vela-de-pennywise__BN3D-003260.jpg | https://blacknet3d.com/api/library/download/003260 (login) |
| BN3D-003233 | Soporte para teléfono Batarang |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/soporte-para-telefono-batarang__BN3D-003233.jpg | https://blacknet3d.com/api/library/download/003233 (login) |
| BN3D-003029 | Organizador para pinceles La Contea |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/organizador-para-pinceles-la-contea__BN3D-003029.jpg | https://blacknet3d.com/api/library/download/003029 (login) |
| BN3D-002888 | Soporte para colitas de pelo de vóley |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-colitas-de-pelo-de-voley__BN3D-002888.jpg | https://blacknet3d.com/api/library/download/002888 (login) |
| BN3D-002827 | Soporte de estante moderno |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-de-estante-moderno__BN3D-002827.jpg | https://blacknet3d.com/api/library/download/002827 (login) |
| BN3D-002791 | Soporte de incienso espada samurái |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-de-incienso-espada-samurai__BN3D-002791.jpg | https://blacknet3d.com/api/library/download/002791 (login) |
| BN3D-002790 | Soporte para brochas de maquillaje — Lazo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-brochas-de-maquillaje-lazo__BN3D-002790.jpg | https://blacknet3d.com/api/library/download/002790 (login) |
| BN3D-002770 | Soporte de sombreros de montaje en pared |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-de-sombreros-de-montaje-en-pared__BN3D-002770.jpg | https://blacknet3d.com/api/library/download/002770 (login) |
| BN3D-002749 | Juegos sensoriales de paleta heladas con soporte, 2 tamaños y 2 estilos |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juegos-sensoriales-de-paleta-heladas-con-soporte-2-tamanos-y-2-estilos__BN3D-002749.jpg | https://blacknet3d.com/api/library/download/002749 (login) |
| BN3D-002680 | Soporte para Teléfono de Ajolote |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-telefono-de-ajolote__BN3D-002680.jpg | https://blacknet3d.com/api/library/download/002680 (login) |
| BN3D-002534 | Organizador de escritorio Highland Cow |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/organizador-de-escritorio-highland-cow__BN3D-002534.jpg | https://blacknet3d.com/api/library/download/002534 (login) |
| BN3D-002489 | Soporte para control dragón |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-control-dragon__BN3D-002489.jpg | https://blacknet3d.com/api/library/download/002489 (login) |
| BN3D-002326 | Bandeja de joyas luna creciente gótica |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bandeja-de-joyas-luna-creciente-gotica__BN3D-002326.jpg | https://blacknet3d.com/api/library/download/002326 (login) |
| BN3D-002325 | Organizador de cocina para pileta con pico de drenaje (rejilla) |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/organizador-de-cocina-para-pileta-con-pico-de-drenaje-rejilla__BN3D-002325.jpg | https://blacknet3d.com/api/library/download/002325 (login) |
| BN3D-002322 | Soporte para control de Peter Griffin |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-control-de-peter-griffin__BN3D-002322.jpg | https://blacknet3d.com/api/library/download/002322 (login) |
| BN3D-002311 | Soporte para monitor derecho |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-monitor-derecho__BN3D-002311.jpg | https://blacknet3d.com/api/library/download/002311 (login) |
| BN3D-002310 | Soporte para teléfono móvil en enchufe europeo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-telefono-movil-en-enchufe-europeo__BN3D-002310.jpg | https://blacknet3d.com/api/library/download/002310 (login) |
| BN3D-002309 | Soporte para tablet para auto paramétrico |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/soporte-para-tablet-para-auto-parametrico__BN3D-002309.jpg | https://blacknet3d.com/api/library/download/002309 (login) |
| BN3D-002097 | Soporte para asiento de carreras Recaro |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-asiento-de-carreras-recaro__BN3D-002097.jpg | https://blacknet3d.com/api/library/download/002097 (login) |
| BN3D-002044 | Organizador de joyas y maquillaje Thread Treasure |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-joyas-y-maquillaje-thread-treasure__BN3D-002044.jpg | https://blacknet3d.com/api/library/download/002044 (login) |
| BN3D-002038 | Bisagra rota reforzada para cocina |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bisagra-rota-reforzada-para-cocina__BN3D-002038.jpg | https://blacknet3d.com/api/library/download/002038 (login) |
| BN3D-002008 | Soporte para auriculares Kawaiictus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-auriculares-kawaiictus__BN3D-002008.jpg | https://blacknet3d.com/api/library/download/002008 (login) |
| BN3D-001990 | Hang Units |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/hang-units__BN3D-001990.jpg | https://blacknet3d.com/api/library/download/001990 (login) |
| BN3D-001989 | Hang More |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/hang-more__BN3D-001989.jpg | https://blacknet3d.com/api/library/download/001989 (login) |
| BN3D-001988 | Hang Basics |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/hang-basics__BN3D-001988.jpg | https://blacknet3d.com/api/library/download/001988 (login) |
| BN3D-001987 | Hang All |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/hang-all__BN3D-001987.jpg | https://blacknet3d.com/api/library/download/001987 (login) |
| BN3D-001962 | Embers of the Fallen: lámpara de mesa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/embers-of-the-fallen-lampara-de-mesa__BN3D-001962.jpg | https://blacknet3d.com/api/library/download/001962 (login) |
| BN3D-001946 | Lulla Bug |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lulla-bug__BN3D-001946.jpg | https://blacknet3d.com/api/library/download/001946 (login) |
| BN3D-001935 | Soporte para lata con bata |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-lata-con-bata__BN3D-001935.jpg | https://blacknet3d.com/api/library/download/001935 (login) |
| BN3D-001931 | Auto Ease Kit utilitario para pasajero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/auto-ease-kit-utilitario-para-pasajero__BN3D-001931.jpg | https://blacknet3d.com/api/library/download/001931 (login) |
| BN3D-001930 | Auto Ease Kit completo para pasajero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/auto-ease-kit-completo-para-pasajero__BN3D-001930.jpg | https://blacknet3d.com/api/library/download/001930 (login) |
| BN3D-001929 | Auto Ease Basic Kit para pasajero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/auto-ease-basic-kit-para-pasajero__BN3D-001929.jpg | https://blacknet3d.com/api/library/download/001929 (login) |
| BN3D-001911 | Soporte para lata de campera acolchada |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-lata-de-campera-acolchada__BN3D-001911.jpg | https://blacknet3d.com/api/library/download/001911 (login) |
| BN3D-001902 | Contenedor Pixel Pocket y soporte para fotocards |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/contenedor-pixel-pocket-y-soporte-para-fotocards__BN3D-001902.jpg | https://blacknet3d.com/api/library/download/001902 (login) |
| BN3D-001864 | Portallaves Earth Guardian — Masculino |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/portallaves-earth-guardian-masculino__BN3D-001864.jpg | https://blacknet3d.com/api/library/download/001864 (login) |
| BN3D-001863 | Llavero de Guardiana de la Tierra — Femenina |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-de-guardiana-de-la-tierra-femenina__BN3D-001863.jpg | https://blacknet3d.com/api/library/download/001863 (login) |
| BN3D-001856 | Lámpara de pared Road Rage |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-pared-road-rage__BN3D-001856.jpg | https://blacknet3d.com/api/library/download/001856 (login) |
| BN3D-001815 | Shen Long soporte para control |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/shen-long-soporte-para-control__BN3D-001815.jpg | https://blacknet3d.com/api/library/download/001815 (login) |
| BN3D-001791 | Soporte Alien |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-alien__BN3D-001791.jpg | https://blacknet3d.com/api/library/download/001791 (login) |
| BN3D-001788 | Soporte para cepillos de dientes de pistón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-cepillos-de-dientes-de-piston__BN3D-001788.jpg | https://blacknet3d.com/api/library/download/001788 (login) |
| BN3D-001782 | Organizador de escritorio con tapa para impresora Epson |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-escritorio-con-tapa-para-impresora-epson__BN3D-001782.jpg | https://blacknet3d.com/api/library/download/001782 (login) |
| BN3D-001677 | Soporte para papel higiénico para 3 rollos |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-papel-higienico-para-3-rollos__BN3D-001677.jpg | https://blacknet3d.com/api/library/download/001677 (login) |
| BN3D-001671 | Organizador Omni-Shelf para escritorio y montaje en pared |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-omni-shelf-para-escritorio-y-montaje-en-pared__BN3D-001671.jpg | https://blacknet3d.com/api/library/download/001671 (login) |
| BN3D-001667 | Soporte para control remoto S1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-control-remoto-s1__BN3D-001667.jpg | https://blacknet3d.com/api/library/download/001667 (login) |
| BN3D-001665 | Organizador de mesa de noche Magsafe para Apple Watch |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-de-mesa-de-noche-magsafe-para-apple-watch__BN3D-001665.jpg | https://blacknet3d.com/api/library/download/001665 (login) |
| BN3D-001032 | Soporte para asiento de carreras Recaro |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-asiento-de-carreras-recaro__BN3D-001032.jpg | https://blacknet3d.com/api/library/download/001032 (login) |
| BN3D-001030 | Soporte de incienso Archer |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-de-incienso-archer__BN3D-001030.jpg | https://blacknet3d.com/api/library/download/001030 (login) |
| BN3D-000976 | Clean Kitty |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/clean-kitty__BN3D-000976.jpg | https://blacknet3d.com/api/library/download/000976 (login) |
| BN3D-000975 | Bain de Luxe Kit |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bain-de-luxe-kit__BN3D-000975.jpg | https://blacknet3d.com/api/library/download/000975 (login) |
| BN3D-000963 | Portalápices geométrico tipo 3 (3 estilos) |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/portalapices-geometrico-tipo-3-3-estilos__BN3D-000963.jpg | https://blacknet3d.com/api/library/download/000963 (login) |
| BN3D-000927 | Flex Locker mobiliario modular de escritorio |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flex-locker-mobiliario-modular-de-escritorio__BN3D-000927.jpg | https://blacknet3d.com/api/library/download/000927 (login) |
| BN3D-000917 | Set de escritorio Blobs |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/set-de-escritorio-blobs__BN3D-000917.jpg | https://blacknet3d.com/api/library/download/000917 (login) |
| BN3D-000855 | Portavelas Flame Brace |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/portavelas-flame-brace__BN3D-000855.jpg | https://blacknet3d.com/api/library/download/000855 (login) |
| BN3D-000638 | Grim Reaper Wall Mounted |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/grim-reaper-wall-mounted__BN3D-000638.jpg | https://blacknet3d.com/api/library/download/000638 (login) |

### lamparas (78)

#### Commercialisable candidates: To verify (68)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003553 | Green Lantern Linterna de exhibición |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/green-lantern-linterna-de-exhibicion__BN3D-003553.jpg | https://blacknet3d.com/api/library/download/003553 (login) |
| BN3D-002443 | Lámpara con logo Akatsuki |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-con-logo-akatsuki__BN3D-002443.jpg | https://blacknet3d.com/api/library/download/002443 (login) |
| BN3D-002428 | Nami la Gata Ladrona — Lámpara de sombra |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/nami-la-gata-ladrona-lampara-de-sombra__BN3D-002428.jpg | https://blacknet3d.com/api/library/download/002428 (login) |
| BN3D-002234 | Sukuna Lámpara de Sombra |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/sukuna-lampara-de-sombra__BN3D-002234.jpg | https://blacknet3d.com/api/library/download/002234 (login) |
| BN3D-000887 | Cap and Keep lámpara de mesa y bandeja |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cap-and-keep-lampara-de-mesa-y-bandeja__BN3D-000887.jpg | https://blacknet3d.com/api/library/download/000887 (login) |
| BN3D-000886 | Lámpara ángel corazón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-angel-corazon__BN3D-000886.jpg | https://blacknet3d.com/api/library/download/000886 (login) |
| BN3D-000885 | Lámpara de helado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-helado__BN3D-000885.jpg | https://blacknet3d.com/api/library/download/000885 (login) |
| BN3D-000881 | Lámpara de escritorio v5 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-escritorio-v5__BN3D-000881.jpg | https://blacknet3d.com/api/library/download/000881 (login) |
| BN3D-000880 | Lámpara Dic 25 Paralume Standard Foro 42 mm |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-dic-25-paralume-standard-foro-42-mm__BN3D-000880.jpg | https://blacknet3d.com/api/library/download/000880 (login) |
| BN3D-000879 | Lámpara NANO v9 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-nano-v9__BN3D-000879.jpg | https://blacknet3d.com/api/library/download/000879 (login) |
| BN3D-000878 | Lámpara de hilo Bambu |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-hilo-bambu__BN3D-000878.jpg | https://blacknet3d.com/api/library/download/000878 (login) |
| BN3D-000877 | Lámpara de mesa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa__BN3D-000877.jpg | https://blacknet3d.com/api/library/download/000877 (login) |
| BN3D-000876 | Farol japonés mini con luz de té |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/farol-japones-mini-con-luz-de-te__BN3D-000876.jpg | https://blacknet3d.com/api/library/download/000876 (login) |
| BN3D-000875 | Lámpara 1.5 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-1-5__BN3D-000875.jpg | https://blacknet3d.com/api/library/download/000875 (login) |
| BN3D-000874 | Lámpara colgante InVerso |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-colgante-inverso__BN3D-000874.jpg | https://blacknet3d.com/api/library/download/000874 (login) |
| BN3D-000873 | Lámparas TerraLume |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lamparas-terralume__BN3D-000873.jpg | https://blacknet3d.com/api/library/download/000873 (login) |
| BN3D-000872 | Lámpara Elowen |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-elowen__BN3D-000872.jpg | https://blacknet3d.com/api/library/download/000872 (login) |
| BN3D-000871 | Lámparas IKEA HEMMA STRALA SUNNEBY HAVSDJUP |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lamparas-ikea-hemma-strala-sunneby-havsdjup__BN3D-000871.jpg | https://blacknet3d.com/api/library/download/000871 (login) |
| BN3D-000870 | Nour — La lámpara Tajine |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/nour-la-lampara-tajine__BN3D-000870.jpg | https://blacknet3d.com/api/library/download/000870 (login) |
| BN3D-000869 | Lámpara Vireo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-vireo__BN3D-000869.jpg | https://blacknet3d.com/api/library/download/000869 (login) |
| BN3D-000867 | Lámpara Medusa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-medusa__BN3D-000867.jpg | https://blacknet3d.com/api/library/download/000867 (login) |
| BN3D-000866 | Lámpara de escritorio Turbo Intake |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-escritorio-turbo-intake__BN3D-000866.jpg | https://blacknet3d.com/api/library/download/000866 (login) |
| BN3D-000865 | Lámpara Retro de Cohete |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-retro-de-cohete__BN3D-000865.jpg | https://blacknet3d.com/api/library/download/000865 (login) |
| BN3D-000864 | Lámpara de mesa Dragon Eclipse |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-dragon-eclipse__BN3D-000864.jpg | https://blacknet3d.com/api/library/download/000864 (login) |
| BN3D-000863 | Lámpara elegante acanalada con interior de reloj de arena |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-elegante-acanalada-con-interior-de-reloj-de-arena__BN3D-000863.jpg | https://blacknet3d.com/api/library/download/000863 (login) |
| BN3D-000862 | Lámpara cúbica |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-cubica__BN3D-000862.jpg | https://blacknet3d.com/api/library/download/000862 (login) |
| BN3D-000861 | Lámpara Round Hedral |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-round-hedral__BN3D-000861.jpg | https://blacknet3d.com/api/library/download/000861 (login) |
| BN3D-000860 | Lámpara de ambiente Voronoi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-ambiente-voronoi__BN3D-000860.jpg | https://blacknet3d.com/api/library/download/000860 (login) |
| BN3D-000859 | Lámpara moderna |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-moderna__BN3D-000859.jpg | https://blacknet3d.com/api/library/download/000859 (login) |
| BN3D-000858 | Mini farol gótico para vela tealight |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mini-farol-gotico-para-vela-tealight__BN3D-000858.jpg | https://blacknet3d.com/api/library/download/000858 (login) |
| BN3D-000856 | Lámpara de pared de calabaza en llamas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-pared-de-calabaza-en-llamas__BN3D-000856.jpg | https://blacknet3d.com/api/library/download/000856 (login) |
| BN3D-000853 | Lámpara enchufable Light of the party |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-enchufable-light-of-the-party__BN3D-000853.jpg | https://blacknet3d.com/api/library/download/000853 (login) |
| BN3D-000852 | Lámpara de mesa de abducción OVNI |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-de-abduccion-ovni__BN3D-000852.jpg | https://blacknet3d.com/api/library/download/000852 (login) |
| BN3D-000850 | Lámpara colgante moderna 004 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-colgante-moderna-004__BN3D-000850.jpg | https://blacknet3d.com/api/library/download/000850 (login) |
| BN3D-000849 | Lámpara de vino derramado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-vino-derramado__BN3D-000849.jpg | https://blacknet3d.com/api/library/download/000849 (login) |
| BN3D-000848 | Lámpara de mesa Love Arrangement |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-love-arrangement__BN3D-000848.jpg | https://blacknet3d.com/api/library/download/000848 (login) |
| BN3D-000847 | Lámpara de escritorio bonsái |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-escritorio-bonsai__BN3D-000847.jpg | https://blacknet3d.com/api/library/download/000847 (login) |
| BN3D-000846 | Lámpara prisma trenzada triple |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-prisma-trenzada-triple__BN3D-000846.jpg | https://blacknet3d.com/api/library/download/000846 (login) |
| BN3D-000845 | Lámpara Helix |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-helix__BN3D-000845.jpg | https://blacknet3d.com/api/library/download/000845 (login) |
| BN3D-000838 | Soporte de batería para lámpara Fall Guys |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-de-bateria-para-lampara-fall-guys__BN3D-000838.jpg | https://blacknet3d.com/api/library/download/000838 (login) |
| BN3D-000835 | Lámpara Mjolnir |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-mjolnir__BN3D-000835.jpg | https://blacknet3d.com/api/library/download/000835 (login) |
| BN3D-000832 | Pantalla de lámpara ACDC |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pantalla-de-lampara-acdc__BN3D-000832.jpg | https://blacknet3d.com/api/library/download/000832 (login) |
| BN3D-000830 | Lámpara de El Principito |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-el-principito__BN3D-000830.jpg | https://blacknet3d.com/api/library/download/000830 (login) |
| BN3D-000829 | Lámpara de mesa LUMALINE |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-lumaline__BN3D-000829.jpg | https://blacknet3d.com/api/library/download/000829 (login) |
| BN3D-000828 | Lámpara Lamina |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-lamina__BN3D-000828.jpg | https://blacknet3d.com/api/library/download/000828 (login) |
| BN3D-000827 | Lámpara Neuro |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-neuro__BN3D-000827.jpg | https://blacknet3d.com/api/library/download/000827 (login) |
| BN3D-000826 | Lámpara Fallout |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-fallout__BN3D-000826.jpg | https://blacknet3d.com/api/library/download/000826 (login) |
| BN3D-000823 | Gran lámpara de pared de león |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gran-lampara-de-pared-de-leon__BN3D-000823.jpg | https://blacknet3d.com/api/library/download/000823 (login) |
| BN3D-000821 | Lámpara de pared búho nocturno |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-pared-buho-nocturno__BN3D-000821.jpg | https://blacknet3d.com/api/library/download/000821 (login) |
| BN3D-000819 | Lámpara Mars de 150 mm para lámpara LED HiRes sin soportes |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-mars-de-150-mm-para-lampara-led-hires-sin-soportes__BN3D-000819.jpg | https://blacknet3d.com/api/library/download/000819 (login) |
| BN3D-000818 | Lámpara Luna grande 200 mm alta resolución E14 Ikea Strala |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-luna-grande-200-mm-alta-resolucion-e14-ikea-strala__BN3D-000818.jpg | https://blacknet3d.com/api/library/download/000818 (login) |
| BN3D-000817 | Lámpara Tierra 150 mm para lámpara LED |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-tierra-150-mm-para-lampara-led__BN3D-000817.jpg | https://blacknet3d.com/api/library/download/000817 (login) |
| BN3D-000816 | Lámpara Saturno 150 mm para lámpara LED, alta resolución, sin soportes |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-saturno-150-mm-para-lampara-led-alta-resolucion-sin-soportes__BN3D-000816.jpg | https://blacknet3d.com/api/library/download/000816 (login) |
| BN3D-000815 | Lámpara gato de luna |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-gato-de-luna__BN3D-000815.jpg | https://blacknet3d.com/api/library/download/000815 (login) |
| BN3D-000814 | Lámpara de dachshund Staffbull |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-dachshund-staffbull__BN3D-000814.jpg | https://blacknet3d.com/api/library/download/000814 (login) |
| BN3D-000813 | Lámpara Chihuahua Staffbull |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-chihuahua-staffbull__BN3D-000813.jpg | https://blacknet3d.com/api/library/download/000813 (login) |
| BN3D-000812 | Lámpara bulldog Staffbull |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-bulldog-staffbull__BN3D-000812.jpg | https://blacknet3d.com/api/library/download/000812 (login) |
| BN3D-000811 | Lámpara de Zoro |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-zoro__BN3D-000811.jpg | https://blacknet3d.com/api/library/download/000811 (login) |
| BN3D-000810 | Lámpara Huevo de Dragón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-huevo-de-dragon__BN3D-000810.jpg | https://blacknet3d.com/api/library/download/000810 (login) |
| BN3D-000809 | Lámpara de huevo retorcido |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-huevo-retorcido__BN3D-000809.jpg | https://blacknet3d.com/api/library/download/000809 (login) |
| BN3D-000808 | Globo aerostático — lámpara de globo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/globo-aerostatico-lampara-de-globo__BN3D-000808.jpg | https://blacknet3d.com/api/library/download/000808 (login) |
| BN3D-000807 | Lámpara esférica de gyroid |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-esferica-de-gyroid__BN3D-000807.jpg | https://blacknet3d.com/api/library/download/000807 (login) |
| BN3D-000806 | Lámpara de mesa Bright Phases |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-bright-phases__BN3D-000806.jpg | https://blacknet3d.com/api/library/download/000806 (login) |
| BN3D-000804 | Necrodragon Lámpara de Mesa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/necrodragon-lampara-de-mesa__BN3D-000804.jpg | https://blacknet3d.com/api/library/download/000804 (login) |
| BN3D-000803 | Last Grasp Lámpara de mesa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/last-grasp-lampara-de-mesa__BN3D-000803.jpg | https://blacknet3d.com/api/library/download/000803 (login) |
| BN3D-000802 | Lámpara de mesa Night Shroom |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-mesa-night-shroom__BN3D-000802.jpg | https://blacknet3d.com/api/library/download/000802 (login) |
| BN3D-000800 | Pantalla de lámpara Firuze V2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pantalla-de-lampara-firuze-v2__BN3D-000800.jpg | https://blacknet3d.com/api/library/download/000800 (login) |
| BN3D-000799 | Lámpara Geo Sphere |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-geo-sphere__BN3D-000799.jpg | https://blacknet3d.com/api/library/download/000799 (login) |

#### Not commercialisable: protected brand (10)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000844 | Lámpara de pared Creeper de Minecraft para habitación grande |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-pared-creeper-de-minecraft-para-habitacion-grande__BN3D-000844.jpg | https://blacknet3d.com/api/library/download/000844 (login) |
| BN3D-000843 | Lámpara nocturna Ghast de Minecraft |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-nocturna-ghast-de-minecraft__BN3D-000843.jpg | https://blacknet3d.com/api/library/download/000843 (login) |
| BN3D-000842 | Lámpara Minecraft |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-minecraft__BN3D-000842.jpg | https://blacknet3d.com/api/library/download/000842 (login) |
| BN3D-000841 | Lámpara Creeper de Minecraft |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-creeper-de-minecraft__BN3D-000841.jpg | https://blacknet3d.com/api/library/download/000841 (login) |
| BN3D-000840 | Lámpara Redstone de Minecraft |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-redstone-de-minecraft__BN3D-000840.jpg | https://blacknet3d.com/api/library/download/000840 (login) |
| BN3D-000837 | Lámpara Star Wars |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-star-wars__BN3D-000837.jpg | https://blacknet3d.com/api/library/download/000837 (login) |
| BN3D-000836 | Lámpara de las Reliquias de la Muerte de Harry Potter |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-de-las-reliquias-de-la-muerte-de-harry-potter__BN3D-000836.jpg | https://blacknet3d.com/api/library/download/000836 (login) |
| BN3D-000834 | Lámpara Stitch |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-stitch__BN3D-000834.jpg | https://blacknet3d.com/api/library/download/000834 (login) |
| BN3D-000833 | Lámpara Harry Potter |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-harry-potter__BN3D-000833.jpg | https://blacknet3d.com/api/library/download/000833 (login) |
| BN3D-000160 | Lámpara Sombrero Seleccionador — Harry Potter |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/sorting-hat-lamp__BN3D-000160.jpg | https://blacknet3d.com/api/library/download/000160 (login) |

### llavero (74)

#### Commercialisable candidates: To verify (70)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003006 | Llavero COLAPINTO |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/llavero-colapinto__BN3D-003006.jpg | https://blacknet3d.com/api/library/download/003006 (login) |
| BN3D-000677 | Mushroom Container update |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mushroom-container-update__BN3D-000677.jpg | https://blacknet3d.com/api/library/download/000677 (login) |
| BN3D-000346 | Llavero Pez Articulado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-fish__BN3D-000346.jpg | https://blacknet3d.com/api/library/download/000346 (login) |
| BN3D-000345 | Llavero logo Opel con patrón honeycomb — Opel |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-opel-ams__BN3D-000345.jpg | https://blacknet3d.com/api/library/download/000345 (login) |
| BN3D-000344 | Llavero Icono ABS del Tablero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-abs-dashboard-icon__BN3D-000344.jpg | https://blacknet3d.com/api/library/download/000344 (login) |
| BN3D-000343 | Funda para Llave con Forma de Motosierra |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chainsaw-key-cover-stls__BN3D-000343.jpg | https://blacknet3d.com/api/library/download/000343 (login) |
| BN3D-000342 | Llavero Ícono de Combustible Bajo del Tablero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-low-fuel-dashboard-icon__BN3D-000342.jpg | https://blacknet3d.com/api/library/download/000342 (login) |
| BN3D-000341 | Llavero Turbina |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-turbine-fully-3d__BN3D-000341.jpg | https://blacknet3d.com/api/library/download/000341 (login) |
| BN3D-000340 | Llavero Dona Glaseada |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-donut__BN3D-000340.jpg | https://blacknet3d.com/api/library/download/000340 (login) |
| BN3D-000339 | Llavero de porción de pizza |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-pizza__BN3D-000339.jpg | https://blacknet3d.com/api/library/download/000339 (login) |
| BN3D-000334 | Llavero Pastillero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-another-pill-box__BN3D-000334.jpg | https://blacknet3d.com/api/library/download/000334 (login) |
| BN3D-000332 | Llavero Bayoneta M9 — Counter-Strike 2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-cs2-m9-bayonet-charm__BN3D-000332.jpg | https://blacknet3d.com/api/library/download/000332 (login) |
| BN3D-000331 | Llavero Spinner Nike Zoom Mercurial Vapor — Nike |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-spinner-vv-vcdesign__BN3D-000331.jpg | https://blacknet3d.com/api/library/download/000331 (login) |
| BN3D-000327 | Llavero Paleta Helada Zombi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-zombie-ice-cream__BN3D-000327.jpg | https://blacknet3d.com/api/library/download/000327 (login) |
| BN3D-000326 | Llavero Ballerina Cappuccina |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-ballerina-cappuccina-3d-stls__BN3D-000326.jpg | https://blacknet3d.com/api/library/download/000326 (login) |
| BN3D-000325 | Llavero Logo Kia con patrón honeycomb — Kia |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-kia-ams__BN3D-000325.jpg | https://blacknet3d.com/api/library/download/000325 (login) |
| BN3D-000320 | Llavero Neumático Pirelli P Zero F1 — Pirelli |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-pirelli-p-zero-f1__BN3D-000320.jpg | https://blacknet3d.com/api/library/download/000320 (login) |
| BN3D-000319 | Llavero ET en Canasta — E.T. the Extra-Terrestrial |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-et-in-a-basket__BN3D-000319.jpg | https://blacknet3d.com/api/library/download/000319 (login) |
| BN3D-000313 | Llavero Pistón 50cc |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-50ccm-piston__BN3D-000313.jpg | https://blacknet3d.com/api/library/download/000313 (login) |
| BN3D-000312 | Llavero Filtro de Aire Cónico |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-engine-intake__BN3D-000312.jpg | https://blacknet3d.com/api/library/download/000312 (login) |
| BN3D-000309 | Llavero Brr Patapim Baby — Brainrot |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-llaveros-brainrot-baby__BN3D-000309.jpg | https://blacknet3d.com/api/library/download/000309 (login) |
| BN3D-000307 | Llavero Murciélago |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-bat__BN3D-000307.jpg | https://blacknet3d.com/api/library/download/000307 (login) |
| BN3D-000306 | Llavero Parca Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/urban-key-121-t-me__BN3D-000306.jpg | https://blacknet3d.com/api/library/download/000306 (login) |
| BN3D-000305 | Llavero Rifle de Cerrojo V2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-bolt-action-rifle-v2__BN3D-000305.jpg | https://blacknet3d.com/api/library/download/000305 (login) |
| BN3D-000304 | Llavero Elefante Esqueleto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/elephant-skeleton-keychain__BN3D-000304.jpg | https://blacknet3d.com/api/library/download/000304 (login) |
| BN3D-000303 | Llavero Hurón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-ferret__BN3D-000303.jpg | https://blacknet3d.com/api/library/download/000303 (login) |
| BN3D-000300 | Llavero Cápsula Deslizante con Logos |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/o3dlab-logos__BN3D-000300.jpg | https://blacknet3d.com/api/library/download/000300 (login) |
| BN3D-000299 | Llavero de aguacate magnético con corazón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-avocado-bambulab__BN3D-000299.jpg | https://blacknet3d.com/api/library/download/000299 (login) |
| BN3D-000297 | Llavero oso con corazón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-oso-con-corazon__BN3D-000297.jpg | https://blacknet3d.com/api/library/download/000297 (login) |
| BN3D-000295 | Llavero de Taza de Café |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-coffee__BN3D-000295.jpg | https://blacknet3d.com/api/library/download/000295 (login) |
| BN3D-000290 | Llaveros de iconos de aplicaciones iOS — iOS |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ios-app-icon-keychains__BN3D-000290.jpg | https://blacknet3d.com/api/library/download/000290 (login) |
| BN3D-000288 | Llavero Sombrero de San Patricio |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/st-patricks-keychains__BN3D-000288.jpg | https://blacknet3d.com/api/library/download/000288 (login) |
| BN3D-000287 | Llaveros de Cráneos de Animales |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-skeleton-keychains__BN3D-000287.jpg | https://blacknet3d.com/api/library/download/000287 (login) |
| BN3D-000284 | Llavero Zombunny |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-zombunny__BN3D-000284.jpg | https://blacknet3d.com/api/library/download/000284 (login) |
| BN3D-000283 | Llavero Conejo Mago |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-wizard-bunny__BN3D-000283.jpg | https://blacknet3d.com/api/library/download/000283 (login) |
| BN3D-000282 | Llavero Tiny Dragon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-tiny-dragon__BN3D-000282.jpg | https://blacknet3d.com/api/library/download/000282 (login) |
| BN3D-000281 | Llaveros Corazón con Frases Statement |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-statement-keychains__BN3D-000281.jpg | https://blacknet3d.com/api/library/download/000281 (login) |
| BN3D-000279 | Llaveros de superhéroes y villanos |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/plakit-mobile-charms-series-2__BN3D-000279.jpg | https://blacknet3d.com/api/library/download/000279 (login) |
| BN3D-000278 | Llaveros de superhéroes y personajes estilo chibi Serie 2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/plakit-mobile-charms-series-2__BN3D-000278.jpg | https://blacknet3d.com/api/library/download/000278 (login) |
| BN3D-000277 | Llaveros colgantes de superhéroes y cine Serie 1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/plakit-s-mobile-charms-series-1-updated__BN3D-000277.jpg | https://blacknet3d.com/api/library/download/000277 (login) |
| BN3D-000276 | Pack de Llaveros de Símbolos Anime |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-anime-pack__BN3D-000276.jpg | https://blacknet3d.com/api/library/download/000276 (login) |
| BN3D-000274 | Llaveros Stranger Things Vol. 1 — Stranger Things |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-stranger-things__BN3D-000274.jpg | https://blacknet3d.com/api/library/download/000274 (login) |
| BN3D-000272 | Llavero Bichota |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-bichota__BN3D-000272.jpg | https://blacknet3d.com/api/library/download/000272 (login) |
| BN3D-000271 | Llavero Corazón Bad Bunny — Bad Bunny |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-bad-bunny-corazon__BN3D-000271.jpg | https://blacknet3d.com/api/library/download/000271 (login) |
| BN3D-000270 | Llavero Enduro |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-casco-enduro__BN3D-000270.jpg | https://blacknet3d.com/api/library/download/000270 (login) |
| BN3D-000268 | Llavero Cookie Monster |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-cookie-monster__BN3D-000268.jpg | https://blacknet3d.com/api/library/download/000268 (login) |
| BN3D-000267 | Llavero Crack Horn |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mascara-crack-horn__BN3D-000267.jpg | https://blacknet3d.com/api/library/download/000267 (login) |
| BN3D-000266 | Llavero Mini Médico de la Peste |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-mini-medico-de-la-peste__BN3D-000266.jpg | https://blacknet3d.com/api/library/download/000266 (login) |
| BN3D-000265 | Llavero AK-47 Functional Blaster Toy |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-ak-47-functional-blaster-toy__BN3D-000265.jpg | https://blacknet3d.com/api/library/download/000265 (login) |
| BN3D-000264 | Colección de llaveros de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-halloween-collection__BN3D-000264.jpg | https://blacknet3d.com/api/library/download/000264 (login) |
| BN3D-000256 | Flexy Tortuga Slowburn articulada y llavero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-llavero-slowburn-turtle-articulated__BN3D-000256.jpg | https://blacknet3d.com/api/library/download/000256 (login) |
| BN3D-000249 | Llavero de jirafa adorable |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cute-giraffe-keychain__BN3D-000249.jpg | https://blacknet3d.com/api/library/download/000249 (login) |
| BN3D-000247 | Llavero de fresa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-strawberry__BN3D-000247.jpg | https://blacknet3d.com/api/library/download/000247 (login) |
| BN3D-000246 | Llavero Rifle de Pulsos M41A — Aliens |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-m41a-pulse-rifle__BN3D-000246.jpg | https://blacknet3d.com/api/library/download/000246 (login) |
| BN3D-000245 | Llavero Minigun Functional BB Blaster |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-minigun-functional-bb-blaster__BN3D-000245.jpg | https://blacknet3d.com/api/library/download/000245 (login) |
| BN3D-000244 | Kit de 6 llaveros de clubes y estadios de fútbol brasileño |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kit-6-chaveiros-futebol-brasileiro__BN3D-000244.jpg | https://blacknet3d.com/api/library/download/000244 (login) |
| BN3D-000233 | Llaveros con banderas y logo World Cup 2026 — FIFA World Cup |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-fifa-world-cup-2026__BN3D-000233.jpg | https://blacknet3d.com/api/library/download/000233 (login) |
| BN3D-000232 | Pack de 500 llaveros de franquicias variadas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-500-keychains-1__BN3D-000232.jpg | https://blacknet3d.com/api/library/download/000232 (login) |
| BN3D-000231 | Llavero abridor de latas con forma de labios |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/t-me-chaveiro-beijo-abridor__BN3D-000231.jpg | https://blacknet3d.com/api/library/download/000231 (login) |
| BN3D-000230 | Llavero abrebotellas con aro |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/newversionvf__BN3D-000230.jpg | https://blacknet3d.com/api/library/download/000230 (login) |
| BN3D-000228 | Llavero Giratorio de Disco de Freno con Pinza |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-rotating-brake-disc__BN3D-000228.jpg | https://blacknet3d.com/api/library/download/000228 (login) |
| BN3D-000227 | Llavero Zapatilla Nike — Nike |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-nike-shoe__BN3D-000227.jpg | https://blacknet3d.com/api/library/download/000227 (login) |
| BN3D-000225 | Llavero Flor Fidget |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-fidget-flower-cats3d-studio__BN3D-000225.jpg | https://blacknet3d.com/api/library/download/000225 (login) |
| BN3D-000219 | Llavero Vaso Starbucks con Sorbete — Starbucks |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-vaso-starbucks__BN3D-000219.jpg | https://blacknet3d.com/api/library/download/000219 (login) |
| BN3D-000218 | Llavero Mini Bobina de Filamento |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-beautiful-mini-filament__BN3D-000218.jpg | https://blacknet3d.com/api/library/download/000218 (login) |
| BN3D-000217 | Llavero termo y mate |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-termo-y-mate__BN3D-000217.jpg | https://blacknet3d.com/api/library/download/000217 (login) |
| BN3D-000212 | Llavero Mapache con Corazón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-cute-raccoon-with-heart__BN3D-000212.jpg | https://blacknet3d.com/api/library/download/000212 (login) |
| BN3D-000211 | Llavero MAC-10 Functional Blaster Toy |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-mac-10-functional-blaster-toy__BN3D-000211.jpg | https://blacknet3d.com/api/library/download/000211 (login) |
| BN3D-000210 | Llavero Jirafa Esqueleto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/giraf-keychain__BN3D-000210.jpg | https://blacknet3d.com/api/library/download/000210 (login) |
| BN3D-000142 | Flexy Llavero Skeleton Hand |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-llavero-skeleton-hand__BN3D-000142.jpg | https://blacknet3d.com/api/library/download/000142 (login) |

#### Not commercialisable: protected brand (4)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001462 | Llavero con logo de GTA VI AMS |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-con-logo-de-gta-vi-ams__BN3D-001462.jpg | https://blacknet3d.com/api/library/download/001462 (login) |
| BN3D-001276 | Llavero de Hello Kitty |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-de-hello-kitty__BN3D-001276.jpg | https://blacknet3d.com/api/library/download/001276 (login) |
| BN3D-000330 | Llavero Mini Game Boy con Cartucho de Foto Intercambiable — Nintendo |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-mini-game-boy-with-swappable-photo-cartridge__BN3D-000330.jpg | https://blacknet3d.com/api/library/download/000330 (login) |
| BN3D-000315 | Llavero Chop Un Poco de Ruido x20 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-chop-un-poco-de-ruido-x20__BN3D-000315.jpg | https://blacknet3d.com/api/library/download/000315 (login) |

### autos (72)

#### Commercialisable candidates: To verify (72)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003906 | Horch 108 Tipo 40 (auto pesado) |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/horch-108-tipo-40-auto-pesado__BN3D-003906.jpg | https://blacknet3d.com/api/library/download/003906 (login) |
| BN3D-003674 | Tesla Roadster volador |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/tesla-roadster-volador__BN3D-003674.jpg | https://blacknet3d.com/api/library/download/003674 (login) |
| BN3D-003475 | Buick Skylark |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/buick-skylark__BN3D-003475.jpg | https://blacknet3d.com/api/library/download/003475 (login) |
| BN3D-003464 | Lamborghini Countach LP400 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/lamborghini-countach-lp400__BN3D-003464.jpg | https://blacknet3d.com/api/library/download/003464 (login) |
| BN3D-003463 | Ford Mustang Mach-1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/ford-mustang-mach-1__BN3D-003463.jpg | https://blacknet3d.com/api/library/download/003463 (login) |
| BN3D-003290 | Mummy en columpio, adorno para auto |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/mummy-en-columpio-adorno-para-auto__BN3D-003290.jpg | https://blacknet3d.com/api/library/download/003290 (login) |
| BN3D-003225 | RWB Porsche 911 964 Turbo |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/rwb-porsche-911-964-turbo__BN3D-003225.jpg | https://blacknet3d.com/api/library/download/003225 (login) |
| BN3D-002124 | Ford Galaxie 500 Fastback |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/ford-galaxie-500-fastback__BN3D-002124.jpg | https://blacknet3d.com/api/library/download/002124 (login) |
| BN3D-001843 | Porta llaves BMW |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/porta-llaves-bmw__BN3D-001843.jpg | https://blacknet3d.com/api/library/download/001843 (login) |
| BN3D-001534 | Auto sin vidrios |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/auto-sin-vidrios__BN3D-001534.jpg | https://blacknet3d.com/api/library/download/001534 (login) |
| BN3D-001099 | Audi A4 Avant Kit Card |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/audi-a4-avant-kit-card__BN3D-001099.jpg | https://blacknet3d.com/api/library/download/001099 (login) |
| BN3D-001097 | Volkswagen Scirocco Kit Card |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/volkswagen-scirocco-kit-card__BN3D-001097.jpg | https://blacknet3d.com/api/library/download/001097 (login) |
| BN3D-001096 | Porsche 911 996 GT2 Kit Card |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/porsche-911-996-gt2-kit-card__BN3D-001096.jpg | https://blacknet3d.com/api/library/download/001096 (login) |
| BN3D-001095 | Ford Fiesta 2005 Kit Card |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ford-fiesta-2005-kit-card__BN3D-001095.jpg | https://blacknet3d.com/api/library/download/001095 (login) |
| BN3D-001091 | Lamborghini Countach Kit Card completo color único |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lamborghini-countach-kit-card-completo-color-unico__BN3D-001091.jpg | https://blacknet3d.com/api/library/download/001091 (login) |
| BN3D-001090 | VW Golf GTI Mk 1 set completo monocromo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vw-golf-gti-mk-1-set-completo-monocromo__BN3D-001090.jpg | https://blacknet3d.com/api/library/download/001090 (login) |
| BN3D-000798 | Porsche 356 coupé |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/porsche-356-coupe-1948-3d-model__BN3D-000798.jpg | https://blacknet3d.com/api/library/download/000798 (login) |
| BN3D-000795 | Ford Mustang 2024 Dark Horse |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ford-mustang-2024-dark-horse__BN3D-000795.jpg | https://blacknet3d.com/api/library/download/000795 (login) |
| BN3D-000794 | Ford F-100 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/andrey-bezrodny-ford-f-100__BN3D-000794.jpg | https://blacknet3d.com/api/library/download/000794 (login) |
| BN3D-000793 | Volkswagen Voyage |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/volkswagen-voyage__BN3D-000793.jpg | https://blacknet3d.com/api/library/download/000793 (login) |
| BN3D-000789 | Cartoon T1 VW Bus alcancía |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cartoon-t1-vw-bus-piggy-bank__BN3D-000789.jpg | https://blacknet3d.com/api/library/download/000789 (login) |
| BN3D-000788 | Bus VW T1 estilo cartoon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tooned-vw-t1-bus__BN3D-000788.jpg | https://blacknet3d.com/api/library/download/000788 (login) |
| BN3D-000787 | Porsche 911 GT3 RS 992 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/porsche-911-gt3-rs-992-3d-print-model__BN3D-000787.jpg | https://blacknet3d.com/api/library/download/000787 (login) |
| BN3D-000786 | Fiat 128 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vaz__BN3D-000786.jpg | https://blacknet3d.com/api/library/download/000786 (login) |
| BN3D-000785 | Ford F100 1956 pickup de calabazas de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ford-f100-1956-pickup-calabazas-halloween-car-model20251008-1-bz3mdv__BN3D-000785.jpg | https://blacknet3d.com/api/library/download/000785 (login) |
| BN3D-000784 | Ferrari F12 Berlinetta |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/f12-berlinetta__BN3D-000784.jpg | https://blacknet3d.com/api/library/download/000784 (login) |
| BN3D-000782 | Ferrari F40 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ferrari-f40-1987-stancegt20250613-1-326sms__BN3D-000782.jpg | https://blacknet3d.com/api/library/download/000782 (login) |
| BN3D-000781 | Lancer Evolution VI TME |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lancer-evolution__BN3D-000781.jpg | https://blacknet3d.com/api/library/download/000781 (login) |
| BN3D-000778 | Ford GT40, todas las piezas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ford-gt40-all-parts__BN3D-000778.jpg | https://blacknet3d.com/api/library/download/000778 (login) |
| BN3D-000776 | Rolls Royce |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rolls-royce__BN3D-000776.jpg | https://blacknet3d.com/api/library/download/000776 (login) |
| BN3D-000775 | Set Brick Technic R34 GT-R Skyline |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/brick-technic-r34-gt-r-skyline-set__BN3D-000775.jpg | https://blacknet3d.com/api/library/download/000775 (login) |
| BN3D-000774 | Ford Mustang Hoonicorn RTR |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rc-1-10-ford-mustang-hoonicorn-rtr20240730-1-m8juh3__BN3D-000774.jpg | https://blacknet3d.com/api/library/download/000774 (login) |
| BN3D-000773 | DeLorean RC |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/delorian-rc__BN3D-000773.jpg | https://blacknet3d.com/api/library/download/000773 (login) |
| BN3D-000772 | Chevrolet C10 Pickup |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/1964-chevrolet-c10-pickup__BN3D-000772.jpg | https://blacknet3d.com/api/library/download/000772 (login) |
| BN3D-000771 | Alfa Romeo Giulietta Quadrifoglio Verde |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/alfa-romeo-giulietta__BN3D-000771.jpg | https://blacknet3d.com/api/library/download/000771 (login) |
| BN3D-000770 | Buggy modelo 7 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/model-7-buggy-v1-1-0__BN3D-000770.jpg | https://blacknet3d.com/api/library/download/000770 (login) |
| BN3D-000767 | BMW M4 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bmw-m4__BN3D-000767.jpg | https://blacknet3d.com/api/library/download/000767 (login) |
| BN3D-000759 | Toyota GR Supra escala modelo pro kit |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/toyota-gr-supra-scale-model-pro-kit__BN3D-000759.jpg | https://blacknet3d.com/api/library/download/000759 (login) |
| BN3D-000758 | Ford Mustang |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ford-mustang-1969-3d-model__BN3D-000758.jpg | https://blacknet3d.com/api/library/download/000758 (login) |
| BN3D-000757 | Jeep Rubicon LP |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jeep-rubicon-lp-3d-model__BN3D-000757.jpg | https://blacknet3d.com/api/library/download/000757 (login) |
| BN3D-000756 | Tesla Cybertruck mid-poly |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tesla-cybertruck-mid-poly-3d-model__BN3D-000756.jpg | https://blacknet3d.com/api/library/download/000756 (login) |
| BN3D-000752 | VW T2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/vw-t2__BN3D-000752.jpg | https://blacknet3d.com/api/library/download/000752 (login) |
| BN3D-000750 | Renault Clio V6 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/renault-clio-v6__BN3D-000750.jpg | https://blacknet3d.com/api/library/download/000750 (login) |
| BN3D-000749 | Renault Magnum |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/renault-magnum__BN3D-000749.jpg | https://blacknet3d.com/api/library/download/000749 (login) |
| BN3D-000748 | Ford Mustang Mach-1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ford-mustang-mach-1__BN3D-000748.jpg | https://blacknet3d.com/api/library/download/000748 (login) |
| BN3D-000746 | Nissan Skyline ER34 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/nissan-skyline-er34-1__BN3D-000746.jpg | https://blacknet3d.com/api/library/download/000746 (login) |
| BN3D-000745 | Nissan 200SX Origin Labo Drift Racing |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/nissan-200sx-originlabo-drift-racing20250906-1-dops2a__BN3D-000745.jpg | https://blacknet3d.com/api/library/download/000745 (login) |
| BN3D-000744 | Nissan Fairlady 240Z |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/nissan-fairlady-240z__BN3D-000744.jpg | https://blacknet3d.com/api/library/download/000744 (login) |
| BN3D-000742 | Porsche 911 GT3 Touring |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/porsche-911-gt3-touring-3d-print-model__BN3D-000742.jpg | https://blacknet3d.com/api/library/download/000742 (login) |
| BN3D-000741 | Ford Ranger Raptor 2018 Baja Extreme |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ford-ranger-raptor-2018-baja-extreme__BN3D-000741.jpg | https://blacknet3d.com/api/library/download/000741 (login) |
| BN3D-000740 | Nissan GTR Nismo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/files-3846903-nissan-gtr-nismo__BN3D-000740.jpg | https://blacknet3d.com/api/library/download/000740 (login) |
| BN3D-000739 | Toyota GR 86 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/toyota-gr-86__BN3D-000739.jpg | https://blacknet3d.com/api/library/download/000739 (login) |
| BN3D-000731 | Lamborghini Gallardo LP570-4 Superleggera |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lamborghini-gallardo-lp570-4-superleggera-virtualvehicles__BN3D-000731.jpg | https://blacknet3d.com/api/library/download/000731 (login) |
| BN3D-000729 | Chevrolet Caravan 75 Brasileña |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chevrolet-caravan-75-brasileira__BN3D-000729.jpg | https://blacknet3d.com/api/library/download/000729 (login) |
| BN3D-000728 | Volkswagen Voyage 2 Puertas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/volkswagen-voyage-2-portas__BN3D-000728.jpg | https://blacknet3d.com/api/library/download/000728 (login) |
| BN3D-000727 | Toyota Corolla E70 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/toyota-corola-e70__BN3D-000727.jpg | https://blacknet3d.com/api/library/download/000727 (login) |
| BN3D-000725 | Mercedes-Benz S-Class W140 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mercedes-benz-s-class-w140-virtualvehicles__BN3D-000725.jpg | https://blacknet3d.com/api/library/download/000725 (login) |
| BN3D-000724 | BMW 5 E34 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bmw-5-e34-virtualvehicles__BN3D-000724.jpg | https://blacknet3d.com/api/library/download/000724 (login) |
| BN3D-000723 | Fiat 500 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/fiat-500-2021-virtualvehicles__BN3D-000723.jpg | https://blacknet3d.com/api/library/download/000723 (login) |
| BN3D-000722 | Chevrolet HHR |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chevrolet-hhr-virtualvehicles__BN3D-000722.jpg | https://blacknet3d.com/api/library/download/000722 (login) |
| BN3D-000721 | Land Rover Range Rover Evoque R Dynamic |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/land-rover-range-rover-evoque-r-dynamic__BN3D-000721.jpg | https://blacknet3d.com/api/library/download/000721 (login) |
| BN3D-000720 | Rancher 4x4 Wagon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/model-6-rancher-4x4-wagon-v1-0-3-1__BN3D-000720.jpg | https://blacknet3d.com/api/library/download/000720 (login) |
| BN3D-000719 | Capó con toma de aire para Rancher 4x4 Modelo 1, 2, 6 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/hood-with-scoop-for-rancher-4x4-model-1-2-6__BN3D-000719.jpg | https://blacknet3d.com/api/library/download/000719 (login) |
| BN3D-000718 | Chevrolet Apache |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chevrolet-apache__BN3D-000718.jpg | https://blacknet3d.com/api/library/download/000718 (login) |
| BN3D-000717 | Custom 1944 Willys Jeep |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/custom-1944-willys-jeep__BN3D-000717.jpg | https://blacknet3d.com/api/library/download/000717 (login) |
| BN3D-000715 | 004 67 alfa romeo 33 stradale wwc |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/004-67-alfa-romeo-33-stradale-wwc__BN3D-000715.jpg | https://blacknet3d.com/api/library/download/000715 (login) |
| BN3D-000713 | 006 porsche 959 wwc |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/006-porsche-959-wwc__BN3D-000713.jpg | https://blacknet3d.com/api/library/download/000713 (login) |
| BN3D-000712 | Volkswagen Amarok |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/volkswagen-amarok__BN3D-000712.jpg | https://blacknet3d.com/api/library/download/000712 (login) |
| BN3D-000324 | Llavero Chevrolet con patrón honeycomb — Chevrolet |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-chevrolet-ams__BN3D-000324.jpg | https://blacknet3d.com/api/library/download/000324 (login) |
| BN3D-000323 | Llavero Logo Nissan con Patrón Panal — Nissan |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-nissan-ams__BN3D-000323.jpg | https://blacknet3d.com/api/library/download/000323 (login) |
| BN3D-000235 | Llavero Porsche 911 Turbo — Porsche |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-porsche-911-turbo__BN3D-000235.jpg | https://blacknet3d.com/api/library/download/000235 (login) |
| BN3D-000234 | Llavero BMW E30 — BMW |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-bmw-e30__BN3D-000234.jpg | https://blacknet3d.com/api/library/download/000234 (login) |

### mario (69)

#### Not commercialisable: protected brand (69)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004386 | Mario Planta Piraña |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/mario-planta-pirana__BN3D-004386.jpg | https://blacknet3d.com/api/library/download/004386 (login) |
| BN3D-004274 | Santa Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/santa-mario__BN3D-004274.jpg | https://blacknet3d.com/api/library/download/004274 (login) |
| BN3D-004149 | Varita mágica giratoria de Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-mario__BN3D-004149.jpg | https://blacknet3d.com/api/library/download/004149 (login) |
| BN3D-004145 | Varita mágica giratoria de Luigi |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-luigi__BN3D-004145.jpg | https://blacknet3d.com/api/library/download/004145 (login) |
| BN3D-004135 | Varita mágica giratoria de Toad |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-toad__BN3D-004135.jpg | https://blacknet3d.com/api/library/download/004135 (login) |
| BN3D-004010 | Llavero de Yoshi x5 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/llavero-de-yoshi-x5__BN3D-004010.jpg | https://blacknet3d.com/api/library/download/004010 (login) |
| BN3D-003698 | Mario Kart |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/mario-kart__BN3D-003698.jpg | https://blacknet3d.com/api/library/download/003698 (login) |
| BN3D-003641 | Yoshi soporte para control |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/yoshi-soporte-para-control__BN3D-003641.jpg | https://blacknet3d.com/api/library/download/003641 (login) |
| BN3D-003630 | Soporte para control de Bowser |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/soporte-para-control-de-bowser__BN3D-003630.jpg | https://blacknet3d.com/api/library/download/003630 (login) |
| BN3D-003423 | Gorra de Luigi con soporte para joystick para PS4 |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/gorra-de-luigi-con-soporte-para-joystick-para-ps4__BN3D-003423.jpg | https://blacknet3d.com/api/library/download/003423 (login) |
| BN3D-003401 | Yoshi |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/yoshi__BN3D-003401.jpg | https://blacknet3d.com/api/library/download/003401 (login) |
| BN3D-003244 | Donkey Kong |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/donkey-kong__BN3D-003244.jpg | https://blacknet3d.com/api/library/download/003244 (login) |
| BN3D-003221 | Luigi Urban Vibes V2 Fan Art No AMS Multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/09/luigi-urban-vibes-v2-fan-art-no-ams-multiparts__BN3D-003221.jpg | https://blacknet3d.com/api/library/download/003221 (login) |
| BN3D-003220 | Mario urban vibes v2 fan art No AMS multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/09/mario-urban-vibes-v2-fan-art-no-ams-multiparts__BN3D-003220.jpg | https://blacknet3d.com/api/library/download/003220 (login) |
| BN3D-003206 | Koopa de Super Mario Bros con sombrero de Luigi |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/koopa-de-super-mario-bros-con-sombrero-de-luigi__BN3D-003206.jpg | https://blacknet3d.com/api/library/download/003206 (login) |
| BN3D-003100 | Luigi |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/luigi__BN3D-003100.jpg | https://blacknet3d.com/api/library/download/003100 (login) |
| BN3D-003058 | Triciclo Saw Mario No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/09/triciclo-saw-mario-no-ams__BN3D-003058.jpg | https://blacknet3d.com/api/library/download/003058 (login) |
| BN3D-002963 | Casco de Bowser |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/casco-de-bowser__BN3D-002963.jpg | https://blacknet3d.com/api/library/download/002963 (login) |
| BN3D-002925 | Yoshi sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/yoshi-sin-ams__BN3D-002925.jpg | https://blacknet3d.com/api/library/download/002925 (login) |
| BN3D-002900 | Marco decorativo de arcade de Donkey Kong, kit sin soportes y sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/marco-decorativo-de-arcade-de-donkey-kong-kit-sin-soportes-y-sin-ams__BN3D-002900.jpg | https://blacknet3d.com/api/library/download/002900 (login) |
| BN3D-002899 | Marco para imagen del juego arcade de Super Mario Bros, kit sin soportes, No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/marco-para-imagen-del-juego-arcade-de-super-mario-bros-kit-sin-soportes-no-ams__BN3D-002899.jpg | https://blacknet3d.com/api/library/download/002899 (login) |
| BN3D-002833 | Toad Sapo No se necesita AMS Película de Super Mario 23 cm |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/toad-sapo-no-se-necesita-ams-pelicula-de-super-mario-23-cm__BN3D-002833.jpg | https://blacknet3d.com/api/library/download/002833 (login) |
| BN3D-002820 | Diorama de Lumali de Super Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/diorama-de-lumali-de-super-mario__BN3D-002820.jpg | https://blacknet3d.com/api/library/download/002820 (login) |
| BN3D-002535 | Barril de Donkey Kong |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/barril-de-donkey-kong__BN3D-002535.jpg | https://blacknet3d.com/api/library/download/002535 (login) |
| BN3D-002419 | Diorama de Baby Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/diorama-de-baby-mario__BN3D-002419.jpg | https://blacknet3d.com/api/library/download/002419 (login) |
| BN3D-002390 | Vasos de Mario, Luigi, Bowser Jr., Bowser, Hongo, Peach, Yoshi y Rosalina |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/vasos-de-mario-luigi-bowser-jr-bowser-hongo-peach-yoshi-y-rosalina__BN3D-002390.jpg | https://blacknet3d.com/api/library/download/002390 (login) |
| BN3D-002389 | Vaso Bowser |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/vaso-bowser__BN3D-002389.jpg | https://blacknet3d.com/api/library/download/002389 (login) |
| BN3D-002267 | Super Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/super-mario__BN3D-002267.jpg | https://blacknet3d.com/api/library/download/002267 (login) |
| BN3D-002249 | Yoshi Super Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/yoshi-super-mario__BN3D-002249.jpg | https://blacknet3d.com/api/library/download/002249 (login) |
| BN3D-002147 | Bowser Jr. Wonder Palomera |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/bowser-jr-wonder-palomera__BN3D-002147.jpg | https://blacknet3d.com/api/library/download/002147 (login) |
| BN3D-002146 | Mario tanooki mapache palomera |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/mario-tanooki-mapache-palomera__BN3D-002146.jpg | https://blacknet3d.com/api/library/download/002146 (login) |
| BN3D-002084 | Casco de Bowser Jr |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/casco-de-bowser-jr__BN3D-002084.jpg | https://blacknet3d.com/api/library/download/002084 (login) |
| BN3D-002078 | Super Mario Galaxy Movie |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/super-mario-galaxy-movie__BN3D-002078.jpg | https://blacknet3d.com/api/library/download/002078 (login) |
| BN3D-001845 | Ladrillo roto y tubería de Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/ladrillo-roto-y-tuberia-de-mario__BN3D-001845.jpg | https://blacknet3d.com/api/library/download/001845 (login) |
| BN3D-001831 | Mini Donkey Kong |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mini-donkey-kong__BN3D-001831.jpg | https://blacknet3d.com/api/library/download/001831 (login) |
| BN3D-001827 | Super Mario soporte para llaves tipo tubería — Koopa |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/super-mario-soporte-para-llaves-tipo-tuberia-koopa__BN3D-001827.jpg | https://blacknet3d.com/api/library/download/001827 (login) |
| BN3D-001758 | Raven Eye Super Mario Bro |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/raven-eye-super-mario-bro__BN3D-001758.jpg | https://blacknet3d.com/api/library/download/001758 (login) |
| BN3D-001322 | Toad tejido multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/toad-tejido-multipartes__BN3D-001322.jpg | https://blacknet3d.com/api/library/download/001322 (login) |
| BN3D-001278 | Donkey Kong tejido multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/donkey-kong-tejido-multipartes__BN3D-001278.jpg | https://blacknet3d.com/api/library/download/001278 (login) |
| BN3D-001277 | Bowser tejido multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/bowser-tejido-multipart__BN3D-001277.jpg | https://blacknet3d.com/api/library/download/001277 (login) |
| BN3D-001275 | Yoshi tejido multiparte | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/yoshi-tejido-multiparte__BN3D-001275.jpg | https://blacknet3d.com/api/library/download/001275 (login) |
| BN3D-001261 | Luigi tejido multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/luigi-tejido-multipartes__BN3D-001261.jpg | https://blacknet3d.com/api/library/download/001261 (login) |
| BN3D-001260 | Santa Mario tejido, multiparte | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/santa-mario-tejido-multiparte__BN3D-001260.jpg | https://blacknet3d.com/api/library/download/001260 (login) |
| BN3D-001186 | Super Mario Galaxy tamaño real |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/super-mario-galaxy-tamano-real__BN3D-001186.jpg | https://blacknet3d.com/api/library/download/001186 (login) |
| BN3D-001181 | Princesa Peach urbana |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/princesa-peach-urbana__BN3D-001181.jpg | https://blacknet3d.com/api/library/download/001181 (login) |
| BN3D-000929 | Dispensador de pañuelos de Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/dispensador-de-panuelos-de-mario__BN3D-000929.jpg | https://blacknet3d.com/api/library/download/000929 (login) |
| BN3D-000705 | Ghostbuster Luigi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/ghostbuster-luigi__BN3D-000705.jpg | https://blacknet3d.com/api/library/download/000705 (login) |
| BN3D-000704 | Vampire Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/vampire-mario__BN3D-000704.jpg | https://blacknet3d.com/api/library/download/000704 (login) |
| BN3D-000697 | Boba Luigi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/boba-luigi__BN3D-000697.jpg | https://blacknet3d.com/api/library/download/000697 (login) |
| BN3D-000696 | Loki Luigi both sizes |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/loki-luigi-both-sizes__BN3D-000696.jpg | https://blacknet3d.com/api/library/download/000696 (login) |
| BN3D-000694 | Iron Mario Both Sizes |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/iron-mario-both-sizes__BN3D-000694.jpg | https://blacknet3d.com/api/library/download/000694 (login) |
| BN3D-000693 | Dry Bones |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/dry-bones__BN3D-000693.jpg | https://blacknet3d.com/api/library/download/000693 (login) |
| BN3D-000692 | yoshi-multi-color20230324-35871-4xq2ml |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/yoshi-multi-color20230324-35871-4xq2ml__BN3D-000692.jpg | https://blacknet3d.com/api/library/download/000692 (login) |
| BN3D-000691 | Luigi vigilante |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/luigi-vigilante__BN3D-000691.jpg | https://blacknet3d.com/api/library/download/000691 (login) |
| BN3D-000690 | Mario Bowser Mug |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mario-bowser-mug__BN3D-000690.jpg | https://blacknet3d.com/api/library/download/000690 (login) |
| BN3D-000688 | PLA N PA — Batman Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pla-n-pa-batman-mario__BN3D-000688.jpg | https://blacknet3d.com/api/library/download/000688 (login) |
| BN3D-000684 | Donkey Kong |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/donkey-kong__BN3D-000684.jpg | https://blacknet3d.com/api/library/download/000684 (login) |
| BN3D-000682 | Clown Car Display updated 051224 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/clown-car-display-updated-051224__BN3D-000682.jpg | https://blacknet3d.com/api/library/download/000682 (login) |
| BN3D-000681 | Bowser lightsaber |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/bowser-lightsaber__BN3D-000681.jpg | https://blacknet3d.com/api/library/download/000681 (login) |
| BN3D-000679 | 225 Mini Peach |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/225-mini-peach__BN3D-000679.jpg | https://blacknet3d.com/api/library/download/000679 (login) |
| BN3D-000678 | 2 Goomba Mario Hat |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/2-goomba-mario-hat__BN3D-000678.jpg | https://blacknet3d.com/api/library/download/000678 (login) |
| BN3D-000676 | 220 Chill Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/220-chill-mario__BN3D-000676.jpg | https://blacknet3d.com/api/library/download/000676 (login) |
| BN3D-000640 | SOPORTE DRY BONES MARIO |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-dry-bones-mario__BN3D-000640.jpg | https://blacknet3d.com/api/library/download/000640 (login) |
| BN3D-000243 | Llavero Mario — Super Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/super-mario-patreon__BN3D-000243.jpg | https://blacknet3d.com/api/library/download/000243 (login) |
| BN3D-000216 | Llaveros de Super Mario x6 — Super Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-super-mario-key-chain__BN3D-000216.jpg | https://blacknet3d.com/api/library/download/000216 (login) |
| BN3D-000215 | Set de Posavasos de Super Mario x6 con Caja Bloque ? — Super Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/super-mario-coasters__BN3D-000215.jpg | https://blacknet3d.com/api/library/download/000215 (login) |
| BN3D-000179 | Yoshi Sith — Super Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/yoshi-joins-the-dark-side__BN3D-000179.jpg | https://blacknet3d.com/api/library/download/000179 (login) |
| BN3D-000158 | Mario Musculoso — Super Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/muscle-mario__BN3D-000158.jpg | https://blacknet3d.com/api/library/download/000158 (login) |
| BN3D-000157 | Luigi Musculoso — Super Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/muscle-luigi__BN3D-000157.jpg | https://blacknet3d.com/api/library/download/000157 (login) |

### one piece (51)

#### Not commercialisable: protected brand (51)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004431 | Fan art de Dracule Mihawk No AMS multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/12/fan-art-de-dracule-mihawk-no-ams-multiparts__BN3D-004431.jpg | https://blacknet3d.com/api/library/download/004431 (login) |
| BN3D-004425 | Franklin y Chop |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/franklin-y-chop__BN3D-004425.jpg | https://blacknet3d.com/api/library/download/004425 (login) |
| BN3D-004331 | Barco de Luffy |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/barco-de-luffy__BN3D-004331.jpg | https://blacknet3d.com/api/library/download/004331 (login) |
| BN3D-004257 | Portgas D. Ace |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/portgas-d-ace__BN3D-004257.jpg | https://blacknet3d.com/api/library/download/004257 (login) |
| BN3D-004148 | Varita mágica giratoria de Luffy |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-luffy__BN3D-004148.jpg | https://blacknet3d.com/api/library/download/004148 (login) |
| BN3D-004095 | Fake Luffy terminado |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/fake-luffy-terminado__BN3D-004095.jpg | https://blacknet3d.com/api/library/download/004095 (login) |
| BN3D-003931 | Luffy Funko flag |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/luffy-funko-flag__BN3D-003931.jpg | https://blacknet3d.com/api/library/download/003931 (login) |
| BN3D-003753 | Tony Tony Chopper en forma Horn Point de One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/tony-tony-chopper-en-forma-horn-point-de-one-piece__BN3D-003753.jpg | https://blacknet3d.com/api/library/download/003753 (login) |
| BN3D-003732 | Colección One Piece de DTR Studio |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/coleccion-one-piece-de-dtr-studio__BN3D-003732.jpg | https://blacknet3d.com/api/library/download/003732 (login) |
| BN3D-003592 | Luffy Marineford |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/luffy-marineford__BN3D-003592.jpg | https://blacknet3d.com/api/library/download/003592 (login) |
| BN3D-003482 | Zoro 2 katana colapsable |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/zoro-2-katana-colapsable__BN3D-003482.jpg | https://blacknet3d.com/api/library/download/003482 (login) |
| BN3D-003461 | Escultura de Franky |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/escultura-de-franky__BN3D-003461.jpg | https://blacknet3d.com/api/library/download/003461 (login) |
| BN3D-003459 | Portgas D. Ace |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/portgas-d-ace__BN3D-003459.jpg | https://blacknet3d.com/api/library/download/003459 (login) |
| BN3D-003370 | Zoro tamaño real |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/zoro-tamano-real__BN3D-003370.jpg | https://blacknet3d.com/api/library/download/003370 (login) |
| BN3D-003143 | Sanji Final |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/sanji-final__BN3D-003143.jpg | https://blacknet3d.com/api/library/download/003143 (login) |
| BN3D-003066 | Fanart de Nico Robin |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/fanart-de-nico-robin__BN3D-003066.jpg | https://blacknet3d.com/api/library/download/003066 (login) |
| BN3D-003064 | Fanart de Zoro (35 cm — parte más alta) |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/fanart-de-zoro-35-cm-parte-mas-alta__BN3D-003064.jpg | https://blacknet3d.com/api/library/download/003064 (login) |
| BN3D-002927 | Cráneo Zoro |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/craneo-zoro__BN3D-002927.jpg | https://blacknet3d.com/api/library/download/002927 (login) |
| BN3D-002926 | Caveira Luffy |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/caveira-luffy__BN3D-002926.jpg | https://blacknet3d.com/api/library/download/002926 (login) |
| BN3D-002862 | Cráneo de Luffy Gear 5 — Edición especial |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/craneo-de-luffy-gear-5-edicion-especial__BN3D-002862.jpg | https://blacknet3d.com/api/library/download/002862 (login) |
| BN3D-002859 | #013 — Calavera Chopper |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/013-calavera-chopper__BN3D-002859.jpg | https://blacknet3d.com/api/library/download/002859 (login) |
| BN3D-002858 | Cráneo de Sanji |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/craneo-de-sanji__BN3D-002858.jpg | https://blacknet3d.com/api/library/download/002858 (login) |
| BN3D-002512 | Nami de One Piece en bronce |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/nami-de-one-piece-en-bronce__BN3D-002512.jpg | https://blacknet3d.com/api/library/download/002512 (login) |
| BN3D-002438 | Lámpara de sombra Luffy Gear 5 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-sombra-luffy-gear-5__BN3D-002438.jpg | https://blacknet3d.com/api/library/download/002438 (login) |
| BN3D-002432 | Lámpara One Piece Luffy |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-one-piece-luffy__BN3D-002432.jpg | https://blacknet3d.com/api/library/download/002432 (login) |
| BN3D-002431 | Lámpara de proyección de luz y sombra Luffy Gear 5 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-proyeccion-de-luz-y-sombra-luffy-gear-5__BN3D-002431.jpg | https://blacknet3d.com/api/library/download/002431 (login) |
| BN3D-002426 | One Piece — Clicks antiestrés — Luffy, Zoro, Sanji, Usopp |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/one-piece-clicks-antiestres-luffy-zoro-sanji-usopp__BN3D-002426.jpg | https://blacknet3d.com/api/library/download/002426 (login) |
| BN3D-002425 | Logotipo de la tripulación pirata Clickers antiestrés de One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/logotipo-de-la-tripulacion-pirata-clickers-antiestres-de-one-piece__BN3D-002425.jpg | https://blacknet3d.com/api/library/download/002425 (login) |
| BN3D-002352 | Luffy Chibi 90 mm |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/luffy-chibi-90-mm__BN3D-002352.jpg | https://blacknet3d.com/api/library/download/002352 (login) |
| BN3D-002281 | Roronoa Zoro |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/roronoa-zoro__BN3D-002281.jpg | https://blacknet3d.com/api/library/download/002281 (login) |
| BN3D-002228 | Clickers inquietos de One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/clickers-inquietos-de-one-piece__BN3D-002228.jpg | https://blacknet3d.com/api/library/download/002228 (login) |
| BN3D-002225 | Imanes de One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/imanes-de-one-piece__BN3D-002225.jpg | https://blacknet3d.com/api/library/download/002225 (login) |
| BN3D-002224 | Llaveros de One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/llaveros-de-one-piece__BN3D-002224.jpg | https://blacknet3d.com/api/library/download/002224 (login) |
| BN3D-002221 | Panel de manga de Luffy Gear 5 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/panel-de-manga-de-luffy-gear-5__BN3D-002221.jpg | https://blacknet3d.com/api/library/download/002221 (login) |
| BN3D-002218 | Thousand Sunny — One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/thousand-sunny-one-piece__BN3D-002218.jpg | https://blacknet3d.com/api/library/download/002218 (login) |
| BN3D-002132 | Luffy |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/luffy__BN3D-002132.jpg | https://blacknet3d.com/api/library/download/002132 (login) |
| BN3D-002126 | Sanji urban |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/sanji-urban__BN3D-002126.jpg | https://blacknet3d.com/api/library/download/002126 (login) |
| BN3D-002052 | Soporte para control de caracol de One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-control-de-caracol-de-one-piece__BN3D-002052.jpg | https://blacknet3d.com/api/library/download/002052 (login) |
| BN3D-002050 | Zoro con espada en la boca |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/zoro-con-espada-en-la-boca__BN3D-002050.jpg | https://blacknet3d.com/api/library/download/002050 (login) |
| BN3D-002046 | Collar de Monkey D Luffy |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/collar-de-monkey-d-luffy__BN3D-002046.jpg | https://blacknet3d.com/api/library/download/002046 (login) |
| BN3D-002045 | Zoro |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/zoro__BN3D-002045.jpg | https://blacknet3d.com/api/library/download/002045 (login) |
| BN3D-001830 | Luffy fan art No AMS multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/luffy-fan-art-no-ams-multiparts__BN3D-001830.jpg | https://blacknet3d.com/api/library/download/001830 (login) |
| BN3D-001829 | Zoro fan art No AMS multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/zoro-fan-art-no-ams-multiparts__BN3D-001829.jpg | https://blacknet3d.com/api/library/download/001829 (login) |
| BN3D-001807 | Usopp de One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/usopp-de-one-piece__BN3D-001807.jpg | https://blacknet3d.com/api/library/download/001807 (login) |
| BN3D-001516 | Luffy Flexi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/luffy-flexi__BN3D-001516.jpg | https://blacknet3d.com/api/library/download/001516 (login) |
| BN3D-001407 | Figuras Chibi de Luffy |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/figuras-chibi-de-luffy__BN3D-001407.jpg | https://blacknet3d.com/api/library/download/001407 (login) |
| BN3D-001381 | Lámpara multiposiciones de Luffy, el rey de los piratas |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lampara-multiposiciones-de-luffy-el-rey-de-los-piratas__BN3D-001381.jpg | https://blacknet3d.com/api/library/download/001381 (login) |
| BN3D-001257 | Zoro Normal Version |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/zoro-normal-version__BN3D-001257.jpg | https://blacknet3d.com/api/library/download/001257 (login) |
| BN3D-001240 | Nico Robin tejida multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/nico-robin-tejida-multipartes__BN3D-001240.jpg | https://blacknet3d.com/api/library/download/001240 (login) |
| BN3D-001229 | Nami |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/nami__BN3D-001229.jpg | https://blacknet3d.com/api/library/download/001229 (login) |
| BN3D-001172 | Shaka Sculpture |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/shaka-sculpture__BN3D-001172.jpg | https://blacknet3d.com/api/library/download/001172 (login) |

### navidad (43)

#### Commercialisable candidates: To verify (41)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004408 | 3 copos de nieve — colgantes para árbol de Navidad v2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/3-copos-de-nieve-colgantes-para-arbol-de-navidad-v2__BN3D-004408.jpg | https://blacknet3d.com/api/library/download/004408 (login) |
| BN3D-004407 | Mirko con traje de Santa |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/mirko-con-traje-de-santa__BN3D-004407.jpg | https://blacknet3d.com/api/library/download/004407 (login) |
| BN3D-004401 | Árbol de Navidad articulado |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/arbol-de-navidad-articulado__BN3D-004401.jpg | https://blacknet3d.com/api/library/download/004401 (login) |
| BN3D-004391 | Papá Noel atascado en la chimenea — Lámpara |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/papa-noel-atascado-en-la-chimenea-lampara__BN3D-004391.jpg | https://blacknet3d.com/api/library/download/004391 (login) |
| BN3D-004390 | Bombilla navideña luminosa fidget clicker |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/bombilla-navidena-luminosa-fidget-clicker__BN3D-004390.jpg | https://blacknet3d.com/api/library/download/004390 (login) |
| BN3D-004382 | Papá Noel divertido con saco de regalos colgante |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/papa-noel-divertido-con-saco-de-regalos-colgante__BN3D-004382.jpg | https://blacknet3d.com/api/library/download/004382 (login) |
| BN3D-004364 | Árbol de Navidad (lámpara LED o decoración) |  | To | https://blacknet3d.com/wp-content/uploads/2026/12/arbol-de-navidad-lampara-led-o-decoracion__BN3D-004364.jpg | https://blacknet3d.com/api/library/download/004364 (login) |
| BN3D-004321 | Fidget de resorte de Cascanueces de Navidad – Imprime en su lugar |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/fidget-de-resorte-de-cascanueces-de-navidad-imprime-en-su-lugar__BN3D-004321.jpg | https://blacknet3d.com/api/library/download/004321 (login) |
| BN3D-004320 | Árbol de Navidad con resorte antiestrés impreso en una sola pieza |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/arbol-de-navidad-con-resorte-antiestres-impreso-en-una-sola-pieza__BN3D-004320.jpg | https://blacknet3d.com/api/library/download/004320 (login) |
| BN3D-004315 | Mímico de caja de regalo navideña |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/mimico-de-caja-de-regalo-navidena__BN3D-004315.jpg | https://blacknet3d.com/api/library/download/004315 (login) |
| BN3D-004297 | Santa colgando en el trineo |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/santa-colgando-en-el-trineo__BN3D-004297.jpg | https://blacknet3d.com/api/library/download/004297 (login) |
| BN3D-004281 | Árbol de Navidad de dibujo animado |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/arbol-de-navidad-de-dibujo-animado__BN3D-004281.jpg | https://blacknet3d.com/api/library/download/004281 (login) |
| BN3D-004280 | Cascanueces de Navidad |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/cascanueces-de-navidad__BN3D-004280.jpg | https://blacknet3d.com/api/library/download/004280 (login) |
| BN3D-004279 | Rudolph el reno de nariz roja |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/rudolph-el-reno-de-nariz-roja__BN3D-004279.jpg | https://blacknet3d.com/api/library/download/004279 (login) |
| BN3D-004278 | Papá Noel |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/papa-noel__BN3D-004278.jpg | https://blacknet3d.com/api/library/download/004278 (login) |
| BN3D-004261 | Duende navideño adorable articulado flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/duende-navideno-adorable-articulado-flexi__BN3D-004261.jpg | https://blacknet3d.com/api/library/download/004261 (login) |
| BN3D-004256 | Árbol de Navidad de gimnasio con discos sobre una barra |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/arbol-de-navidad-de-gimnasio-con-discos-sobre-una-barra__BN3D-004256.jpg | https://blacknet3d.com/api/library/download/004256 (login) |
| BN3D-004205 | Santa con ojos, versión 1, cabeza recortada v2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/santa-con-ojos-version-1-cabeza-recortada-v2__BN3D-004205.jpg | https://blacknet3d.com/api/library/download/004205 (login) |
| BN3D-004154 | El bastón mágico giratorio de Papá Noel |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/el-baston-magico-giratorio-de-papa-noel__BN3D-004154.jpg | https://blacknet3d.com/api/library/download/004154 (login) |
| BN3D-004126 | Bola de Navidad Loca – Edición Feliz |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bola-de-navidad-loca-edicion-feliz__BN3D-004126.jpg | https://blacknet3d.com/api/library/download/004126 (login) |
| BN3D-004123 | Bola de Navidad Loca |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/bola-de-navidad-loca__BN3D-004123.jpg | https://blacknet3d.com/api/library/download/004123 (login) |
| BN3D-004098 | Set de adornos navideños |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/set-de-adornos-navidenos__BN3D-004098.jpg | https://blacknet3d.com/api/library/download/004098 (login) |
| BN3D-004084 | Jarrones de árbol de Navidad tejidos acogedores |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/jarrones-de-arbol-de-navidad-tejidos-acogedores__BN3D-004084.jpg | https://blacknet3d.com/api/library/download/004084 (login) |
| BN3D-004033 | Set de decoración navideña — copos de nieve detallados |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/set-de-decoracion-navidena-copos-de-nieve-detallados__BN3D-004033.jpg | https://blacknet3d.com/api/library/download/004033 (login) |
| BN3D-003913 | Rudolf, reno navideño |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/rudolf-reno-navideno__BN3D-003913.jpg | https://blacknet3d.com/api/library/download/003913 (login) |
| BN3D-003741 | Muñeco de nieve navideño para tea light |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/muneco-de-nieve-navideno-para-tea-light__BN3D-003741.jpg | https://blacknet3d.com/api/library/download/003741 (login) |
| BN3D-003738 | Llavero de muñeco de nieve navideño |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/llavero-de-muneco-de-nieve-navideno__BN3D-003738.jpg | https://blacknet3d.com/api/library/download/003738 (login) |
| BN3D-003610 | Jack Santa Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/jack-santa-chibi__BN3D-003610.jpg | https://blacknet3d.com/api/library/download/003610 (login) |
| BN3D-003606 | Barril a tamaño real de Pesadilla antes de Navidad |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/barril-a-tamano-real-de-pesadilla-antes-de-navidad__BN3D-003606.jpg | https://blacknet3d.com/api/library/download/003606 (login) |
| BN3D-003605 | Lock tamaño real |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/lock-tamano-real__BN3D-003605.jpg | https://blacknet3d.com/api/library/download/003605 (login) |
| BN3D-003604 | Shock a tamaño real (Nightmare Before Christmas) |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/shock-a-tamano-real-nightmare-before-christmas__BN3D-003604.jpg | https://blacknet3d.com/api/library/download/003604 (login) |
| BN3D-002023 | Pesebre navideño tejido |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pesebre-navideno-tejido__BN3D-002023.jpg | https://blacknet3d.com/api/library/download/002023 (login) |
| BN3D-002002 | Árbol de Navidad Saltarín |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/arbol-de-navidad-saltarin__BN3D-002002.jpg | https://blacknet3d.com/api/library/download/002002 (login) |
| BN3D-001956 | Corona de bienvenida con ciervo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/corona-de-bienvenida-con-ciervo__BN3D-001956.jpg | https://blacknet3d.com/api/library/download/001956 (login) |
| BN3D-001942 | Llaveros de perros rechonchos, Karol, Santa Claus y la Muerte |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llaveros-de-perros-rechonchos-karol-santa-claus-y-la-muerte__BN3D-001942.jpg | https://blacknet3d.com/api/library/download/001942 (login) |
| BN3D-001937 | Beary Christmas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/beary-christmas__BN3D-001937.jpg | https://blacknet3d.com/api/library/download/001937 (login) |
| BN3D-001925 | Árbol de Papá Noel Secreto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/arbol-de-papa-noel-secreto__BN3D-001925.jpg | https://blacknet3d.com/api/library/download/001925 (login) |
| BN3D-001920 | Corona navideña Santa Paws |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/corona-navidena-santa-paws__BN3D-001920.jpg | https://blacknet3d.com/api/library/download/001920 (login) |
| BN3D-001919 | Corona de Santa Claws |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/corona-de-santa-claws__BN3D-001919.jpg | https://blacknet3d.com/api/library/download/001919 (login) |
| BN3D-001916 | Recipiente para premios de reno |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/recipiente-para-premios-de-reno__BN3D-001916.jpg | https://blacknet3d.com/api/library/download/001916 (login) |
| BN3D-001888 | Santa con gancho |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/santa-con-gancho__BN3D-001888.jpg | https://blacknet3d.com/api/library/download/001888 (login) |

#### Not commercialisable: protected brand (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002269 | Stitch Edición Navidad |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/stitch-edicion-navidad__BN3D-002269.jpg | https://blacknet3d.com/api/library/download/002269 (login) |
| BN3D-002064 | Stitch de Navidad con caja de regalo |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/stitch-de-navidad-con-caja-de-regalo__BN3D-002064.jpg | https://blacknet3d.com/api/library/download/002064 (login) |

### disney (34)

#### Not commercialisable: protected brand (34)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004400 | Mickey y Minnie en Navidad |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/mickey-y-minnie-en-navidad__BN3D-004400.jpg | https://blacknet3d.com/api/library/download/004400 (login) |
| BN3D-003673 | Mickey Mouse urbano — edición graffiti |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/mickey-mouse-urbano-edicion-graffiti__BN3D-003673.jpg | https://blacknet3d.com/api/library/download/003673 (login) |
| BN3D-003105 | Mickey V2 Final |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/mickey-v2-final__BN3D-003105.jpg | https://blacknet3d.com/api/library/download/003105 (login) |
| BN3D-002907 | Pato Donald articulado flexi |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pato-donald-articulado-flexi__BN3D-002907.jpg | https://blacknet3d.com/api/library/download/002907 (login) |
| BN3D-002836 | Mochila propulsora de Buzz Lightyear |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/mochila-propulsora-de-buzz-lightyear__BN3D-002836.jpg | https://blacknet3d.com/api/library/download/002836 (login) |
| BN3D-002577 | Mickey Mouse Clásico |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/mickey-mouse-clasico__BN3D-002577.jpg | https://blacknet3d.com/api/library/download/002577 (login) |
| BN3D-002302 | Pato Donald |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pato-donald__BN3D-002302.jpg | https://blacknet3d.com/api/library/download/002302 (login) |
| BN3D-002255 | Versión navideña de Mickey Mouse |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/version-navidena-de-mickey-mouse__BN3D-002255.jpg | https://blacknet3d.com/api/library/download/002255 (login) |
| BN3D-002252 | Winnie the Pooh Edición Navidad |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/winnie-the-pooh-edicion-navidad__BN3D-002252.jpg | https://blacknet3d.com/api/library/download/002252 (login) |
| BN3D-002251 | Winnie the Pooh |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/winnie-the-pooh__BN3D-002251.jpg | https://blacknet3d.com/api/library/download/002251 (login) |
| BN3D-002207 | Buzz Lightyear de Toy Story |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/buzz-lightyear-de-toy-story__BN3D-002207.jpg | https://blacknet3d.com/api/library/download/002207 (login) |
| BN3D-002133 | Charmander Stitch crochet sin AMS fan art multipiezas | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/charmander-stitch-crochet-sin-ams-fan-art-multipiezas__BN3D-002133.jpg | https://blacknet3d.com/api/library/download/002133 (login) |
| BN3D-002130 | Donald Duck Edición Vibes Urbanas Hip Hop Clásico |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/donald-duck-edicion-vibes-urbanas-hip-hop-clasico__BN3D-002130.jpg | https://blacknet3d.com/api/library/download/002130 (login) |
| BN3D-002106 | Buzz Lightyear |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/buzz-lightyear__BN3D-002106.jpg | https://blacknet3d.com/api/library/download/002106 (login) |
| BN3D-001783 | Buzz Lightyear |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/buzz-lightyear__BN3D-001783.jpg | https://blacknet3d.com/api/library/download/001783 (login) |
| BN3D-001723 | Pato Donald cómic |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pato-donald-comic__BN3D-001723.jpg | https://blacknet3d.com/api/library/download/001723 (login) |
| BN3D-001477 | Buzz Lightyear |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/buzz-lightyear__BN3D-001477.jpg | https://blacknet3d.com/api/library/download/001477 (login) |
| BN3D-001358 | Donald Kombat Guardian (Verde) |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/donald-kombat-guardian-verde__BN3D-001358.jpg | https://blacknet3d.com/api/library/download/001358 (login) |
| BN3D-001214 | Stitch Crochet tejido |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/stitch-crochet-tejido__BN3D-001214.jpg | https://blacknet3d.com/api/library/download/001214 (login) |
| BN3D-001101 | Buzz Lightyear set completo de armadura |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/buzz-lightyear-set-completo-de-armadura__BN3D-001101.jpg | https://blacknet3d.com/api/library/download/001101 (login) |
| BN3D-001086 | Porta latas de Buzz Lightyear de Toy Story |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/porta-latas-de-buzz-lightyear-de-toy-story__BN3D-001086.jpg | https://blacknet3d.com/api/library/download/001086 (login) |
| BN3D-000831 | Stitch Ohana caja de luz y marco de escritorio |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/stitch-ohana-caja-de-luz-y-marco-de-escritorio__BN3D-000831.jpg | https://blacknet3d.com/api/library/download/000831 (login) |
| BN3D-000585 | Goofy estilo Peaky Blinders — Fan Art |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/goofy-peaky-blinders-urban-vibes-fan-art-disney__BN3D-000585.jpg | https://blacknet3d.com/api/library/download/000585 (login) |
| BN3D-000333 | Llavero Flexy Stitch — Lilo & Stitch |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-llavero-john-munoz-stitch__BN3D-000333.jpg | https://blacknet3d.com/api/library/download/000333 (login) |
| BN3D-000311 | Llavero Alien de Toy Story — Toy Story |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/toy-story-alien__BN3D-000311.jpg | https://blacknet3d.com/api/library/download/000311 (login) |
| BN3D-000197 | Mickey Rapero — Disney |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mickey-urbanvibe__BN3D-000197.jpg | https://blacknet3d.com/api/library/download/000197 (login) |
| BN3D-000188 | Llavero Jessie Baby — Toy Story |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-jessie-toy-story__BN3D-000188.jpg | https://blacknet3d.com/api/library/download/000188 (login) |
| BN3D-000187 | Llavero Buzz Lightyear — Toy Story |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-buzz-lightyear__BN3D-000187.jpg | https://blacknet3d.com/api/library/download/000187 (login) |
| BN3D-000186 | Llavero Flexy Slinky Dog — Toy Story |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-llavero-toy-story-slinky__BN3D-000186.jpg | https://blacknet3d.com/api/library/download/000186 (login) |
| BN3D-000185 | Llavero Hamm — Toy Story |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-hamm-toy-story__BN3D-000185.jpg | https://blacknet3d.com/api/library/download/000185 (login) |
| BN3D-000184 | Llavero Rex — Toy Story |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-toy-story-rex__BN3D-000184.jpg | https://blacknet3d.com/api/library/download/000184 (login) |
| BN3D-000183 | Llavero Alienígenas de Toy Story — Toy Story |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-toy-story-aliens__BN3D-000183.jpg | https://blacknet3d.com/api/library/download/000183 (login) |
| BN3D-000161 | Donald Duck Urbano — Disney |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/donald-duck-urban-vibes__BN3D-000161.jpg | https://blacknet3d.com/api/library/download/000161 (login) |
| BN3D-000156 | Daisy Duck Urbana — Disney |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/daisy-nike__BN3D-000156.jpg | https://blacknet3d.com/api/library/download/000156 (login) |

### dc (32)

#### Not commercialisable: protected brand (32)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004376 | Batman 90s No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/12/batman-90s-no-ams__BN3D-004376.jpg | https://blacknet3d.com/api/library/download/004376 (login) |
| BN3D-004263 | Harley Quinn |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/harley-quinn__BN3D-004263.jpg | https://blacknet3d.com/api/library/download/004263 (login) |
| BN3D-004062 | Batman Knightfall Cowl |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/batman-knightfall-cowl__BN3D-004062.jpg | https://blacknet3d.com/api/library/download/004062 (login) |
| BN3D-004020 | Pikachu Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/pikachu-batman__BN3D-004020.jpg | https://blacknet3d.com/api/library/download/004020 (login) |
| BN3D-003936 | Harley Quinn |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/harley-quinn__BN3D-003936.jpg | https://blacknet3d.com/api/library/download/003936 (login) |
| BN3D-003570 | Armadura medieval de Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/armadura-medieval-de-batman__BN3D-003570.jpg | https://blacknet3d.com/api/library/download/003570 (login) |
| BN3D-003559 | Batman sobre el Batseñal |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/batman-sobre-el-batsenal__BN3D-003559.jpg | https://blacknet3d.com/api/library/download/003559 (login) |
| BN3D-003439 | Estatua de Wonder Woman |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/estatua-de-wonder-woman__BN3D-003439.jpg | https://blacknet3d.com/api/library/download/003439 (login) |
| BN3D-003226 | Máscara de Batman para perros de hocico corto |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/mascara-de-batman-para-perros-de-hocico-corto__BN3D-003226.jpg | https://blacknet3d.com/api/library/download/003226 (login) |
| BN3D-002971 | Casco de Lego Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/casco-de-lego-batman__BN3D-002971.jpg | https://blacknet3d.com/api/library/download/002971 (login) |
| BN3D-002861 | Cráneo Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/craneo-batman__BN3D-002861.jpg | https://blacknet3d.com/api/library/download/002861 (login) |
| BN3D-002854 | Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/batman__BN3D-002854.jpg | https://blacknet3d.com/api/library/download/002854 (login) |
| BN3D-002780 | Casco de Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/casco-de-batman__BN3D-002780.jpg | https://blacknet3d.com/api/library/download/002780 (login) |
| BN3D-002778 | Casco de gato de Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/casco-de-gato-de-batman__BN3D-002778.jpg | https://blacknet3d.com/api/library/download/002778 (login) |
| BN3D-002509 | Pingüino de Batman Returns |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pinguino-de-batman-returns__BN3D-002509.jpg | https://blacknet3d.com/api/library/download/002509 (login) |
| BN3D-002461 | Jessica Cruz Green Lantern |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/jessica-cruz-green-lantern__BN3D-002461.jpg | https://blacknet3d.com/api/library/download/002461 (login) |
| BN3D-002381 | Wonder Woman |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/wonder-woman__BN3D-002381.jpg | https://blacknet3d.com/api/library/download/002381 (login) |
| BN3D-002370 | Momoji — Wonder Woman |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/momoji-wonder-woman__BN3D-002370.jpg | https://blacknet3d.com/api/library/download/002370 (login) |
| BN3D-002366 | Harley Quinn |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/harley-quinn__BN3D-002366.jpg | https://blacknet3d.com/api/library/download/002366 (login) |
| BN3D-002345 | Cat Woman |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/cat-woman__BN3D-002345.jpg | https://blacknet3d.com/api/library/download/002345 (login) |
| BN3D-001663 | Poster de Batman Absolute 2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/poster-de-batman-absolute-2__BN3D-001663.jpg | https://blacknet3d.com/api/library/download/001663 (login) |
| BN3D-001422 | Batman Grim Knight Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/batman-grim-knight-chibi__BN3D-001422.jpg | https://blacknet3d.com/api/library/download/001422 (login) |
| BN3D-001388 | Darkseid Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/darkseid-chibi__BN3D-001388.jpg | https://blacknet3d.com/api/library/download/001388 (login) |
| BN3D-001306 | Batman tejido |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/batman-tejido__BN3D-001306.jpg | https://blacknet3d.com/api/library/download/001306 (login) |
| BN3D-001208 | Harley Quinn CW |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/harley-quinn-cw__BN3D-001208.jpg | https://blacknet3d.com/api/library/download/001208 (login) |
| BN3D-001027 | Wonder Woman 200 mm |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/wonder-woman-200-mm__BN3D-001027.jpg | https://blacknet3d.com/api/library/download/001027 (login) |
| BN3D-001004 | Hacha de Batman Absolute |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/hacha-de-batman-absolute__BN3D-001004.jpg | https://blacknet3d.com/api/library/download/001004 (login) |
| BN3D-000700 | Joker Walluigi update |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/joker-walluigi-update__BN3D-000700.jpg | https://blacknet3d.com/api/library/download/000700 (login) |
| BN3D-000699 | Joker Walluigi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/joker-walluigi__BN3D-000699.jpg | https://blacknet3d.com/api/library/download/000699 (login) |
| BN3D-000687 | PLA N PA — Batman Kirby PressPrint |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pla-n-pa-batman-kirby-pressprint__BN3D-000687.jpg | https://blacknet3d.com/api/library/download/000687 (login) |
| BN3D-000351 | Darkseid — DC Comics |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/darkseid__BN3D-000351.jpg | https://blacknet3d.com/api/library/download/000351 (login) |
| BN3D-000255 | Llavero Emblema de Batman — Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-dark-knight__BN3D-000255.jpg | https://blacknet3d.com/api/library/download/000255 (login) |

### terror (27)

#### Commercialisable candidates: To verify (27)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004286 | Michael Jackson Zombie |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/michael-jackson-zombie__BN3D-004286.jpg | https://blacknet3d.com/api/library/download/004286 (login) |
| BN3D-004017 | Ghostface |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/ghostface__BN3D-004017.jpg | https://blacknet3d.com/api/library/download/004017 (login) |
| BN3D-003681 | Chucky |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/chucky__BN3D-003681.jpg | https://blacknet3d.com/api/library/download/003681 (login) |
| BN3D-003680 | Gatito calabaza |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/gatito-calabaza__BN3D-003680.jpg | https://blacknet3d.com/api/library/download/003680 (login) |
| BN3D-003679 | Pug zombie |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/pug-zombie__BN3D-003679.jpg | https://blacknet3d.com/api/library/download/003679 (login) |
| BN3D-003564 | Jason |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/jason__BN3D-003564.jpg | https://blacknet3d.com/api/library/download/003564 (login) |
| BN3D-003538 | Jason Voorhees: el asesino definitivo de Crystal Lake |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/jason-voorhees-el-asesino-definitivo-de-crystal-lake__BN3D-003538.jpg | https://blacknet3d.com/api/library/download/003538 (login) |
| BN3D-003501 | Ghost Panther |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/ghost-panther__BN3D-003501.jpg | https://blacknet3d.com/api/library/download/003501 (login) |
| BN3D-003415 | Chucky sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/chucky-sin-ams__BN3D-003415.jpg | https://blacknet3d.com/api/library/download/003415 (login) |
| BN3D-003393 | GhostFace No AMS Bambu 16 cm | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/ghostface-no-ams-bambu-16-cm__BN3D-003393.jpg | https://blacknet3d.com/api/library/download/003393 (login) |
| BN3D-003345 | ZKULL, Fantasma Urbano |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/zkull-fantasma-urbano__BN3D-003345.jpg | https://blacknet3d.com/api/library/download/003345 (login) |
| BN3D-003340 | Ghostface |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/ghostface__BN3D-003340.jpg | https://blacknet3d.com/api/library/download/003340 (login) |
| BN3D-003326 | Cabeza de zombie |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cabeza-de-zombie__BN3D-003326.jpg | https://blacknet3d.com/api/library/download/003326 (login) |
| BN3D-003321 | Bath Time de Esqueleto |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/bath-time-de-esqueleto__BN3D-003321.jpg | https://blacknet3d.com/api/library/download/003321 (login) |
| BN3D-003315 | Fantasma espeluznante |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/fantasma-espeluznante__BN3D-003315.jpg | https://blacknet3d.com/api/library/download/003315 (login) |
| BN3D-003313 | Ghost Girl detallada |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/ghost-girl-detallada__BN3D-003313.jpg | https://blacknet3d.com/api/library/download/003313 (login) |
| BN3D-003309 | Spooky Garden Ghost 2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/spooky-garden-ghost-2__BN3D-003309.jpg | https://blacknet3d.com/api/library/download/003309 (login) |
| BN3D-003296 | Máscara de calavera con manos esqueleto |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/mascara-de-calavera-con-manos-esqueleto__BN3D-003296.jpg | https://blacknet3d.com/api/library/download/003296 (login) |
| BN3D-002938 | GhostFace The Hater |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/ghostface-the-hater__BN3D-002938.jpg | https://blacknet3d.com/api/library/download/002938 (login) |
| BN3D-002896 | Cara de horror |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cara-de-horror__BN3D-002896.jpg | https://blacknet3d.com/api/library/download/002896 (login) |
| BN3D-001584 | Jason Voorhees |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jason-voorhees__BN3D-001584.jpg | https://blacknet3d.com/api/library/download/001584 (login) |
| BN3D-001582 | Chucky |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chucky__BN3D-001582.jpg | https://blacknet3d.com/api/library/download/001582 (login) |
| BN3D-001579 | Freddy Krueger |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/freddy-krueger__BN3D-001579.jpg | https://blacknet3d.com/api/library/download/001579 (login) |
| BN3D-001574 | Ghostface |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ghostface__BN3D-001574.jpg | https://blacknet3d.com/api/library/download/001574 (login) |
| BN3D-001142 | Zombie Kaws |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/zombie-kaws__BN3D-001142.jpg | https://blacknet3d.com/api/library/download/001142 (login) |
| BN3D-000980 | Mini bowl de caramelo zombie |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mini-bowl-de-caramelo-zombie__BN3D-000980.jpg | https://blacknet3d.com/api/library/download/000980 (login) |
| BN3D-000706 | Ghost Trap |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ghost-trap__BN3D-000706.jpg | https://blacknet3d.com/api/library/download/000706 (login) |

### joystick (27)

#### Not commercialisable: protected brand (27)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002063 | Soporte para control universal de dragón — Kaido |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-control-universal-de-dragon-kaido__BN3D-002063.jpg | https://blacknet3d.com/api/library/download/002063 (login) |
| BN3D-000984 | Soporte para control remoto tipo 4 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-control-remoto-tipo-4__BN3D-000984.jpg | https://blacknet3d.com/api/library/download/000984 (login) |
| BN3D-000964 | Soporte para control tipo 2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-para-control-tipo-2__BN3D-000964.jpg | https://blacknet3d.com/api/library/download/000964 (login) |
| BN3D-000675 | Baby Zombie Minecraft Controller |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/baby-zombie-minecraft-controller__BN3D-000675.jpg | https://blacknet3d.com/api/library/download/000675 (login) |
| BN3D-000670 | Yadon Soporte para control |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/yadon-soporte-para-control__BN3D-000670.jpg | https://blacknet3d.com/api/library/download/000670 (login) |
| BN3D-000667 | Pikachu Soporte para control — Xbox and PS5 Size |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/pikachu-soporte-para-control-xbox-and-ps5-size__BN3D-000667.jpg | https://blacknet3d.com/api/library/download/000667 (login) |
| BN3D-000664 | Mimikyu Soporte para control |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mimikyu-soporte-para-control__BN3D-000664.jpg | https://blacknet3d.com/api/library/download/000664 (login) |
| BN3D-000655 | HoloProps- Spooky Soporte para control |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/holoprops-spooky-soporte-para-control__BN3D-000655.jpg | https://blacknet3d.com/api/library/download/000655 (login) |
| BN3D-000653 | Sauron s Hand from Lord of the Rings Gamepad Stand |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/sauron-s-hand-from-lord-of-the-rings-gamepad-stand__BN3D-000653.jpg | https://blacknet3d.com/api/library/download/000653 (login) |
| BN3D-000652 | Universal Soporte para control- Majin Buu |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/universal-soporte-para-control-majin-buu__BN3D-000652.jpg | https://blacknet3d.com/api/library/download/000652 (login) |
| BN3D-000651 | Crystal Cluster Soporte para control PS5 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/crystal-cluster-soporte-para-control-ps5__BN3D-000651.jpg | https://blacknet3d.com/api/library/download/000651 (login) |
| BN3D-000649 | Wartortle Soporte para control 💙🐢 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/wartortle-soporte-para-control__BN3D-000649.jpg | https://blacknet3d.com/api/library/download/000649 (login) |
| BN3D-000647 | Luffy Soporte para control |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/luffy-soporte-para-control__BN3D-000647.jpg | https://blacknet3d.com/api/library/download/000647 (login) |
| BN3D-000646 | Lapras Soporte para control — Multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/lapras-soporte-para-control-multiparts__BN3D-000646.jpg | https://blacknet3d.com/api/library/download/000646 (login) |
| BN3D-000643 | Speaker Man — Soporte para joystick |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/speaker-man-joystick-holder-by-kmorra3d__BN3D-000643.jpg | https://blacknet3d.com/api/library/download/000643 (login) |
| BN3D-000639 | Omni-Man — Soporte para joystick |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/omniman-joystick-holder-by-kmorra3d__BN3D-000639.jpg | https://blacknet3d.com/api/library/download/000639 (login) |
| BN3D-000636 | Going Bananas Dual Controller Grip |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/going-bananas-dual-controller-grip__BN3D-000636.jpg | https://blacknet3d.com/api/library/download/000636 (login) |
| BN3D-000634 | Mario Controller Stand2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mario-controller-stand2__BN3D-000634.jpg | https://blacknet3d.com/api/library/download/000634 (login) |
| BN3D-000632 | Steering Solo Controller Grip |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/steering-solo-controller-grip__BN3D-000632.jpg | https://blacknet3d.com/api/library/download/000632 (login) |
| BN3D-000631 | Kitty Loaf Dock Cover and Controller Holder |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/kitty-loaf-dock-cover-and-controller-holder-a80953cee6__BN3D-000631.jpg | https://blacknet3d.com/api/library/download/000631 (login) |
| BN3D-000630 | Universal Controller Stand Ryu from Street Fighter |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/universal-controller-stand-ryu-from-street-fighter__BN3D-000630.jpg | https://blacknet3d.com/api/library/download/000630 (login) |
| BN3D-000589 | Going Merry - Controller Holder — One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/going-merry-controller-holder-one-piece__BN3D-000589.jpg | https://blacknet3d.com/api/library/download/000589 (login) |
| BN3D-000204 | Soporte para Control Fire Semblance |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/fire-semblance-controller-holder__BN3D-000204.jpg | https://blacknet3d.com/api/library/download/000204 (login) |
| BN3D-000194 | Soporte de Mando Nube Voladora — Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/goku-flying-cloud-controller-holder__BN3D-000194.jpg | https://blacknet3d.com/api/library/download/000194 (login) |
| BN3D-000192 | Soporte de Mando Mano Alienígena de Seis Dedos |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/6-finger-alien-hand-controller-holder__BN3D-000192.jpg | https://blacknet3d.com/api/library/download/000192 (login) |
| BN3D-000191 | Soporte para Mando con Mano Alienígena de 4 Dedos |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/4-finger-alien-hand-controller-holder__BN3D-000191.jpg | https://blacknet3d.com/api/library/download/000191 (login) |
| BN3D-000174 | Soporte para Control Fate of the Fallen |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/organizador-fate-of-the-fallen-controller-6817ff2277__BN3D-000174.jpg | https://blacknet3d.com/api/library/download/000174 (login) |

### halloween (24)

#### Commercialisable candidates: To verify (24)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004332 | Gato espeluznante de primavera impreso en su lugar, juguete antiestrés de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/gato-espeluznante-de-primavera-impreso-en-su-lugar-juguete-antiestres-de-halloween__BN3D-004332.jpg | https://blacknet3d.com/api/library/download/004332 (login) |
| BN3D-004326 | Momia de Halloween con resorte Fidget PiP sin AMS sin soportes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/momia-de-halloween-con-resorte-fidget-pip-sin-ams-sin-soportes__BN3D-004326.jpg | https://blacknet3d.com/api/library/download/004326 (login) |
| BN3D-003677 | Esqueleto y fantasma adorables para figurita de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/esqueleto-y-fantasma-adorables-para-figurita-de-halloween__BN3D-003677.jpg | https://blacknet3d.com/api/library/download/003677 (login) |
| BN3D-003620 | Portavelas de calaveras para vela tea light de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/portavelas-de-calaveras-para-vela-tea-light-de-halloween__BN3D-003620.jpg | https://blacknet3d.com/api/library/download/003620 (login) |
| BN3D-003595 | Pumpkin Luna |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/pumpkin-luna__BN3D-003595.jpg | https://blacknet3d.com/api/library/download/003595 (login) |
| BN3D-003361 | Caldero tortuga de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/caldero-tortuga-de-halloween__BN3D-003361.jpg | https://blacknet3d.com/api/library/download/003361 (login) |
| BN3D-003359 | Calabaza prohibida |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/calabaza-prohibida__BN3D-003359.jpg | https://blacknet3d.com/api/library/download/003359 (login) |
| BN3D-003358 | Candkin, dispensador de golosinas de calabaza |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/candkin-dispensador-de-golosinas-de-calabaza__BN3D-003358.jpg | https://blacknet3d.com/api/library/download/003358 (login) |
| BN3D-003357 | Portavelas Cat-O-Lantern |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/portavelas-cat-o-lantern__BN3D-003357.jpg | https://blacknet3d.com/api/library/download/003357 (login) |
| BN3D-003354 | Frasco fantasma de Halloween v2 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/frasco-fantasma-de-halloween-v2__BN3D-003354.jpg | https://blacknet3d.com/api/library/download/003354 (login) |
| BN3D-003332 | Corset de caja torácica esqueleto para Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/corset-de-caja-toracica-esqueleto-para-halloween__BN3D-003332.jpg | https://blacknet3d.com/api/library/download/003332 (login) |
| BN3D-003331 | Screw nail through head zombie prop |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/screw-nail-through-head-zombie-prop__BN3D-003331.jpg | https://blacknet3d.com/api/library/download/003331 (login) |
| BN3D-003323 | Cartel de pared de Boo para Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cartel-de-pared-de-boo-para-halloween__BN3D-003323.jpg | https://blacknet3d.com/api/library/download/003323 (login) |
| BN3D-003319 | Tocador de puerta de calavera pirata para Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/tocador-de-puerta-de-calavera-pirata-para-halloween__BN3D-003319.jpg | https://blacknet3d.com/api/library/download/003319 (login) |
| BN3D-003316 | Mini calabaza ornamental para luz de té |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/mini-calabaza-ornamental-para-luz-de-te__BN3D-003316-1.jpg | https://blacknet3d.com/api/library/download/003316 (login) |
| BN3D-003314 | Candelabro fantasma divertido de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/candelabro-fantasma-divertido-de-halloween__BN3D-003314.jpg | https://blacknet3d.com/api/library/download/003314 (login) |
| BN3D-003311 | Cuenco araña de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cuenco-arana-de-halloween__BN3D-003311.jpg | https://blacknet3d.com/api/library/download/003311 (login) |
| BN3D-003291 | Cuenco murciélago para Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cuenco-murcielago-para-halloween__BN3D-003291.jpg | https://blacknet3d.com/api/library/download/003291 (login) |
| BN3D-002810 | Control deslizante de murciélagos de Halloween fidget abatible |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/control-deslizante-de-murcielagos-de-halloween-fidget-abatible__BN3D-002810.jpg | https://blacknet3d.com/api/library/download/002810 (login) |
| BN3D-002753 | Pequeña calabaza capas antiestrés (3 estilos) |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pequena-calabaza-capas-antiestres-3-estilos__BN3D-002753.jpg | https://blacknet3d.com/api/library/download/002753 (login) |
| BN3D-002744 | Fidget de calabaza alta en capas |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/fidget-de-calabaza-alta-en-capas__BN3D-002744.jpg | https://blacknet3d.com/api/library/download/002744 (login) |
| BN3D-002742 | Mini Rebanada de Tarta de Calabaza Pixelada y Molde para Tarta |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mini-rebanada-de-tarta-de-calabaza-pixelada-y-molde-para-tarta__BN3D-002742.jpg | https://blacknet3d.com/api/library/download/002742 (login) |
| BN3D-000973 | Melted Treatkeeper Portacaramelos |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/melted-treatkeeper-portacaramelos__BN3D-000973.jpg | https://blacknet3d.com/api/library/download/000973 (login) |
| BN3D-000269 | Llavero Sombrero de Bruja Fidget |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/witch-hat-fidget__BN3D-000269.jpg | https://blacknet3d.com/api/library/download/000269 (login) |

### dinosaurios (24)

#### Commercialisable candidates: To verify (24)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004175 | Estegosaurio relleno |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/estegosaurio-relleno__BN3D-004175.jpg | https://blacknet3d.com/api/library/download/004175 (login) |
| BN3D-003478 | Triceratops articulado Bambu Studio |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/triceratops-articulado-bambu-studio__BN3D-003478.jpg | https://blacknet3d.com/api/library/download/003478 (login) |
| BN3D-003457 | T-Rex low poly |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/t-rex-low-poly__BN3D-003457.jpg | https://blacknet3d.com/api/library/download/003457 (login) |
| BN3D-003275 | Esqueleto de Carnotaurus Flexi Factory |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/esqueleto-de-carnotaurus-flexi-factory__BN3D-003275.jpg | https://blacknet3d.com/api/library/download/003275 (login) |
| BN3D-003123 | Soporte para bebida T-Rex Dino |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/soporte-para-bebida-t-rex-dino__BN3D-003123.jpg | https://blacknet3d.com/api/library/download/003123 (login) |
| BN3D-002361 | Lámpara de mesa Mecha T-Rex |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-mesa-mecha-t-rex__BN3D-002361.jpg | https://blacknet3d.com/api/library/download/002361 (login) |
| BN3D-002032 | Velociraptor esqueleto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/velociraptor-esqueleto__BN3D-002032.jpg | https://blacknet3d.com/api/library/download/002032 (login) |
| BN3D-002031 | Triceratops esqueleto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/triceratops-esqueleto__BN3D-002031.jpg | https://blacknet3d.com/api/library/download/002031 (login) |
| BN3D-002029 | Stegosaurus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/stegosaurus__BN3D-002029.jpg | https://blacknet3d.com/api/library/download/002029 (login) |
| BN3D-002028 | Parasaurolophus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/parasaurolophus__BN3D-002028.jpg | https://blacknet3d.com/api/library/download/002028 (login) |
| BN3D-002027 | Esqueleto de Ankylosaurus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/esqueleto-de-ankylosaurus__BN3D-002027.jpg | https://blacknet3d.com/api/library/download/002027 (login) |
| BN3D-001559 | Triceratops bebé flexible para impresión en el lugar |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/triceratops-bebe-flexible-para-impresion-en-el-lugar__BN3D-001559.jpg | https://blacknet3d.com/api/library/download/001559 (login) |
| BN3D-001558 | Flexi bebé T-Rex Print in Place |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexi-bebe-t-rex-print-in-place__BN3D-001558.jpg | https://blacknet3d.com/api/library/download/001558 (login) |
| BN3D-001153 | T-Rex |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/t-rex__BN3D-001153.jpg | https://blacknet3d.com/api/library/download/001153 (login) |
| BN3D-001152 | Braquiosaurio esqueleto Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/braquiosaurio-esqueleto-flexi__BN3D-001152.jpg | https://blacknet3d.com/api/library/download/001152 (login) |
| BN3D-001151 | Spinosaurus Remasterizado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/spinosaurus-remasterizado__BN3D-001151.jpg | https://blacknet3d.com/api/library/download/001151 (login) |
| BN3D-001150 | Flexi Dino Carnotaurus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexi-dino-carnotaurus__BN3D-001150.jpg | https://blacknet3d.com/api/library/download/001150 (login) |
| BN3D-001148 | Flexi Dino Spinosaurus V2.0 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexi-dino-spinosaurus-v2-0__BN3D-001148.jpg | https://blacknet3d.com/api/library/download/001148 (login) |
| BN3D-001147 | Triceratops Skeleton Articulado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/triceratops-skeleton-articulado__BN3D-001147.jpg | https://blacknet3d.com/api/library/download/001147 (login) |
| BN3D-001146 | Brachiosaurus |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/brachiosaurus__BN3D-001146.jpg | https://blacknet3d.com/api/library/download/001146 (login) |
| BN3D-001144 | Velociraptor esqueleto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/velociraptor-esqueleto__BN3D-001144.jpg | https://blacknet3d.com/api/library/download/001144 (login) |
| BN3D-001037 | Rompecabezas de Braquiosaurio |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rompecabezas-de-braquiosaurio__BN3D-001037.jpg | https://blacknet3d.com/api/library/download/001037 (login) |
| BN3D-001036 | Rompecabezas de Stegosaurus Montessori |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rompecabezas-de-stegosaurus-montessori__BN3D-001036.jpg | https://blacknet3d.com/api/library/download/001036 (login) |
| BN3D-000176 | Soporte para Taza T-Rex |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/t-rex-cup-holder__BN3D-000176.jpg | https://blacknet3d.com/api/library/download/000176 (login) |

### star wars (22)

#### Not commercialisable: protected brand (22)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004273 | Grogu Navideño |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/grogu-navideno__BN3D-004273.jpg | https://blacknet3d.com/api/library/download/004273 (login) |
| BN3D-004176 | Chica stormtrooper |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/chica-stormtrooper__BN3D-004176.jpg | https://blacknet3d.com/api/library/download/004176 (login) |
| BN3D-004139 | Varita mágica giratoria de C-3PO |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-c-3po__BN3D-004139.jpg | https://blacknet3d.com/api/library/download/004139 (login) |
| BN3D-004138 | Varita mágica giratoria de Chewbacca |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-chewbacca__BN3D-004138.jpg | https://blacknet3d.com/api/library/download/004138 (login) |
| BN3D-004110 | Minion Star Wars sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/minion-star-wars-sin-ams__BN3D-004110.jpg | https://blacknet3d.com/api/library/download/004110 (login) |
| BN3D-004076 | Vunk Star Wars |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/vunk-star-wars__BN3D-004076.jpg | https://blacknet3d.com/api/library/download/004076 (login) |
| BN3D-003977 | Darth Vader |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/darth-vader__BN3D-003977.jpg | https://blacknet3d.com/api/library/download/003977 (login) |
| BN3D-003709 | Infinity Star Wars |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/infinity-star-wars__BN3D-003709.jpg | https://blacknet3d.com/api/library/download/003709 (login) |
| BN3D-003571 | Casco y armadura mandaloriana pesada remasterizada |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/casco-y-armadura-mandaloriana-pesada-remasterizada__BN3D-003571.jpg | https://blacknet3d.com/api/library/download/003571 (login) |
| BN3D-003271 | Organizador War-Ganizer para Shatterpoint |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/organizador-war-ganizer-para-shatterpoint__BN3D-003271.jpg | https://blacknet3d.com/api/library/download/003271 (login) |
| BN3D-003174 | Star Wars Battlefront |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/star-wars-battlefront__BN3D-003174.jpg | https://blacknet3d.com/api/library/download/003174 (login) |
| BN3D-002970 | Casco de Darth Vader LEGO |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/casco-de-darth-vader-lego__BN3D-002970.jpg | https://blacknet3d.com/api/library/download/002970 (login) |
| BN3D-002475 | Star Wars — Clicker Fidget 2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/star-wars-clicker-fidget-2__BN3D-002475.jpg | https://blacknet3d.com/api/library/download/002475 (login) |
| BN3D-002474 | Star Wars — Clicks Antiestrés |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/star-wars-clicks-antiestres__BN3D-002474.jpg | https://blacknet3d.com/api/library/download/002474 (login) |
| BN3D-002210 | Mandalorian Star Wars |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/mandalorian-star-wars__BN3D-002210.jpg | https://blacknet3d.com/api/library/download/002210 (login) |
| BN3D-002204 | Darth Talon de Star Wars |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/darth-talon-de-star-wars__BN3D-002204.jpg | https://blacknet3d.com/api/library/download/002204 (login) |
| BN3D-001519 | Grogu multicolor articulado | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/grogu-multicolor-articulado__BN3D-001519.jpg | https://blacknet3d.com/api/library/download/001519 (login) |
| BN3D-001319 | Baby Yoda multipart 100% escala | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/baby-yoda-multipart-100-escala__BN3D-001319.jpg | https://blacknet3d.com/api/library/download/001319 (login) |
| BN3D-001318 | Baby Yoda tejido multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/baby-yoda-tejido-multipartes__BN3D-001318.jpg | https://blacknet3d.com/api/library/download/001318 (login) |
| BN3D-001212 | B1 Battle Droid Star Wars Kit Card |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/b1-battle-droid-star-wars-kit-card__BN3D-001212.jpg | https://blacknet3d.com/api/library/download/001212 (login) |
| BN3D-001211 | Dummy13 X StormTrooper |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/dummy13-x-stormtrooper__BN3D-001211.jpg | https://blacknet3d.com/api/library/download/001211 (login) |
| BN3D-001134 | Casco Stormtrooper Lego |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/casco-stormtrooper-lego__BN3D-001134.jpg | https://blacknet3d.com/api/library/download/001134 (login) |

### naruto (19)

#### Not commercialisable: protected brand (19)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004360 | Kakashi Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/kakashi-chibi__BN3D-004360.jpg | https://blacknet3d.com/api/library/download/004360 (login) |
| BN3D-004105 | Uchiha Sasuke |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/uchiha-sasuke__BN3D-004105.jpg | https://blacknet3d.com/api/library/download/004105 (login) |
| BN3D-004090 | Naruto Uzumaki niño fan art No AMS multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/11/naruto-uzumaki-nino-fan-art-no-ams-multiparts__BN3D-004090.jpg | https://blacknet3d.com/api/library/download/004090 (login) |
| BN3D-003239 | Jiraiya x Naruto |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/jiraiya-x-naruto__BN3D-003239.jpg | https://blacknet3d.com/api/library/download/003239 (login) |
| BN3D-003238 | Uzumaki Naruto |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/uzumaki-naruto__BN3D-003238.jpg | https://blacknet3d.com/api/library/download/003238 (login) |
| BN3D-003109 | Naruto |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/naruto__BN3D-003109.jpg | https://blacknet3d.com/api/library/download/003109 (login) |
| BN3D-002931 | Crânio Kakashi |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/cranio-kakashi__BN3D-002931.jpg | https://blacknet3d.com/api/library/download/002931 (login) |
| BN3D-002863 | Naruto Uzumaki en el Modo Sábio de los Seis Caminos |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/naruto-uzumaki-en-el-modo-sabio-de-los-seis-caminos__BN3D-002863.jpg | https://blacknet3d.com/api/library/download/002863 (login) |
| BN3D-002559 | Naruto Modo Sabio |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/naruto-modo-sabio__BN3D-002559.jpg | https://blacknet3d.com/api/library/download/002559 (login) |
| BN3D-002454 | Clicker Akatsuki |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/clicker-akatsuki__BN3D-002454.jpg | https://blacknet3d.com/api/library/download/002454 (login) |
| BN3D-002434 | Lámpara Itachi |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-itachi__BN3D-002434.jpg | https://blacknet3d.com/api/library/download/002434 (login) |
| BN3D-002409 | Itachi Uchiha Collector |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/itachi-uchiha-collector__BN3D-002409.jpg | https://blacknet3d.com/api/library/download/002409 (login) |
| BN3D-002191 | Naruto |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/naruto__BN3D-002191.jpg | https://blacknet3d.com/api/library/download/002191 (login) |
| BN3D-002152 | Naruto Uzumaki Fan Art No AMS Multipart Naruto Shippuden | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/naruto-uzumaki-fan-art-no-ams-multipart-naruto-shippuden__BN3D-002152.jpg | https://blacknet3d.com/api/library/download/002152 (login) |
| BN3D-002144 | Itachi Uchiha fan art multipart sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/itachi-uchiha-fan-art-multipart-sin-ams__BN3D-002144.jpg | https://blacknet3d.com/api/library/download/002144 (login) |
| BN3D-001414 | Hidan de Naruto Shippuden |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/hidan-de-naruto-shippuden__BN3D-001414.jpg | https://blacknet3d.com/api/library/download/001414 (login) |
| BN3D-001339 | Naruto Supreme Studio |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/naruto-supreme-studio__BN3D-001339.jpg | https://blacknet3d.com/api/library/download/001339 (login) |
| BN3D-001270 | Kakashi tejido multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/kakashi-tejido-multipart__BN3D-001270.jpg | https://blacknet3d.com/api/library/download/001270 (login) |
| BN3D-001243 | Jiraiya tejido multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/jiraiya-tejido-multipartes__BN3D-001243.jpg | https://blacknet3d.com/api/library/download/001243 (login) |

### decoracion (16)

#### Commercialisable candidates: To verify (16)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004125 | Cubre caja de pañuelos de Navidad del Grinch |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/cubre-caja-de-panuelos-de-navidad-del-grinch__BN3D-004125.jpg | https://blacknet3d.com/api/library/download/004125 (login) |
| BN3D-004000 | Jarrón estriado en espiral con corte oblicuo |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/jarron-estriado-en-espiral-con-corte-oblicuo__BN3D-004000.jpg | https://blacknet3d.com/api/library/download/004000 (login) |
| BN3D-003999 | Jarrón de celosía entrelazada de doble tono |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/jarron-de-celosia-entrelazada-de-doble-tono__BN3D-003999.jpg | https://blacknet3d.com/api/library/download/003999 (login) |
| BN3D-003742 | Jarrón moderno bicolor sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/11/jarron-moderno-bicolor-sin-ams__BN3D-003742.jpg | https://blacknet3d.com/api/library/download/003742 (login) |
| BN3D-003443 | Maceta calavera |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/maceta-calavera__BN3D-003443.jpg | https://blacknet3d.com/api/library/download/003443 (login) |
| BN3D-003327 | Anatomía silenciosa – Jarrón de huesos |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/anatomia-silenciosa-jarron-de-huesos__BN3D-003327.jpg | https://blacknet3d.com/api/library/download/003327 (login) |
| BN3D-003267 | Maceta y portalápices cabeza vikinga |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/maceta-y-portalapices-cabeza-vikinga__BN3D-003267.jpg | https://blacknet3d.com/api/library/download/003267 (login) |
| BN3D-003125 | Jarrón alto tejido |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/jarron-alto-tejido__BN3D-003125.jpg | https://blacknet3d.com/api/library/download/003125 (login) |
| BN3D-003124 | Jardinera colgante cadena 70-100-130 con bandeja |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/jardinera-colgante-cadena-70-100-130-con-bandeja__BN3D-003124.jpg | https://blacknet3d.com/api/library/download/003124 (login) |
| BN3D-002007 | Gato kawaii con caja para plantas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/gato-kawaii-con-caja-para-plantas__BN3D-002007.jpg | https://blacknet3d.com/api/library/download/002007 (login) |
| BN3D-001949 | Cactus Vase Wall Light |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cactus-vase-wall-light__BN3D-001949.jpg | https://blacknet3d.com/api/library/download/001949 (login) |
| BN3D-001917 | Rootolph Planter |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rootolph-planter__BN3D-001917.jpg | https://blacknet3d.com/api/library/download/001917 (login) |
| BN3D-001670 | Jarrón Blue Leaf Lace |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jarron-blue-leaf-lace__BN3D-001670.jpg | https://blacknet3d.com/api/library/download/001670 (login) |
| BN3D-000947 | Maceta de tubos y escalones |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/maceta-de-tubos-y-escalones__BN3D-000947.jpg | https://blacknet3d.com/api/library/download/000947 (login) |
| BN3D-000945 | Sailor Moon — macetas de Luna, Artemis y Diana |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sailor-moon-macetas-de-luna-artemis-y-diana__BN3D-000945.jpg | https://blacknet3d.com/api/library/download/000945 (login) |
| BN3D-000683 | Cow Plant Personal Use |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cow-plant-personal-use__BN3D-000683.jpg | https://blacknet3d.com/api/library/download/000683 (login) |

### flexy (16)

#### Commercialisable candidates: To verify (16)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000587 | Flexy Velociraptor Ble — Jurassic Park |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-velociraptor-ble-jurassic-park__BN3D-000587.jpg | https://blacknet3d.com/api/library/download/000587 (login) |
| BN3D-000322 | Llavero Flexy Logo Nike — Nike |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-nike-logo__BN3D-000322.jpg | https://blacknet3d.com/api/library/download/000322 (login) |
| BN3D-000293 | Llavero Husky Articulado |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-husky-painted-t-me__BN3D-000293.jpg | https://blacknet3d.com/api/library/download/000293 (login) |
| BN3D-000223 | Flexy Ají Picante Llavero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-chili-pepper__BN3D-000223.jpg | https://blacknet3d.com/api/library/download/000223 (login) |
| BN3D-000222 | Flexy Llavero Berenjena |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-eggplan__BN3D-000222.jpg | https://blacknet3d.com/api/library/download/000222 (login) |
| BN3D-000172 | Flexy Raptor Esqueleto Velociraptor |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-factory-skeleton-raptor-dinosaur-velociraptor__BN3D-000172.jpg | https://blacknet3d.com/api/library/download/000172 (login) |
| BN3D-000166 | Flexy Dinosaurio Esqueleto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/skeleton-dino__BN3D-000166.jpg | https://blacknet3d.com/api/library/download/000166 (login) |
| BN3D-000155 | Flexy Skeleton Snake |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-factory-skeleton-snake__BN3D-000155.jpg | https://blacknet3d.com/api/library/download/000155 (login) |
| BN3D-000154 | Flexy Fox |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-fox__BN3D-000154.jpg | https://blacknet3d.com/api/library/download/000154 (login) |
| BN3D-000152 | Flexy Momia y Sarcófago |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-factory-mummy-and-sarcophagus__BN3D-000152.jpg | https://blacknet3d.com/api/library/download/000152 (login) |
| BN3D-000151 | Flexy Mech Dragon |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-factory-mech-dragon__BN3D-000151.jpg | https://blacknet3d.com/api/library/download/000151 (login) |
| BN3D-000150 | Flexy Mini Skeleton |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-factory-mini-skeleton__BN3D-000150.jpg | https://blacknet3d.com/api/library/download/000150 (login) |
| BN3D-000149 | Flexy Astronaut |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-astronaut__BN3D-000149.jpg | https://blacknet3d.com/api/library/download/000149 (login) |
| BN3D-000145 | Flexy In Place Imperial Dragon20220405 101 Iofbai |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-in-place-imperial-dragon20220405-101-iofbai__BN3D-000145.jpg | https://blacknet3d.com/api/library/download/000145 (login) |
| BN3D-000143 | Flexy FlexiFactory Mini Crocodile |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-flexifactory-mini-crocodile__BN3D-000143.jpg | https://blacknet3d.com/api/library/download/000143 (login) |
| BN3D-000141 | Flexy Skeleton Saber Tooth Tiger |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-factory-skeleton-saber-tooth__BN3D-000141.jpg | https://blacknet3d.com/api/library/download/000141 (login) |

### sonic (15)

#### Not commercialisable: protected brand (15)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004143 | Varitas mágicas giratorias de todos los personajes Sonic |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varitas-magicas-giratorias-de-todos-los-personajes-sonic__BN3D-004143.jpg | https://blacknet3d.com/api/library/download/004143 (login) |
| BN3D-003530 | Silver de Sonic No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/10/silver-de-sonic-no-ams__BN3D-003530.jpg | https://blacknet3d.com/api/library/download/003530 (login) |
| BN3D-002807 | Fortnite Shadow Sprite |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/fortnite-shadow-sprite__BN3D-002807.jpg | https://blacknet3d.com/api/library/download/002807 (login) |
| BN3D-002772 | Sprite Tails de Fortnite |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/sprite-tails-de-fortnite__BN3D-002772.jpg | https://blacknet3d.com/api/library/download/002772 (login) |
| BN3D-002549 | Sonic Urban Vives |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/sonic-urban-vives__BN3D-002549.jpg | https://blacknet3d.com/api/library/download/002549 (login) |
| BN3D-002548 | Sonic Fantastic 4 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/sonic-fantastic-4__BN3D-002548.jpg | https://blacknet3d.com/api/library/download/002548 (login) |
| BN3D-002212 | Shadow Sonic Urbano |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/shadow-sonic-urbano__BN3D-002212.jpg | https://blacknet3d.com/api/library/download/002212 (login) |
| BN3D-001835 | Knuckles de Sonic |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/knuckles-de-sonic__BN3D-001835.jpg | https://blacknet3d.com/api/library/download/001835 (login) |
| BN3D-001732 | Knuckles Punisher |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/knuckles-punisher__BN3D-001732.jpg | https://blacknet3d.com/api/library/download/001732 (login) |
| BN3D-001662 | Sonic Urban |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/sonic-urban__BN3D-001662.jpg | https://blacknet3d.com/api/library/download/001662 (login) |
| BN3D-001449 | Shadow the Hedgehog Sonic |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/shadow-the-hedgehog-sonic__BN3D-001449.jpg | https://blacknet3d.com/api/library/download/001449 (login) |
| BN3D-001256 | Amy Crochet |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/amy-crochet__BN3D-001256.jpg | https://blacknet3d.com/api/library/download/001256 (login) |
| BN3D-001252 | Sonic tejido multicolor | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/sonic-tejido-multicolor__BN3D-001252.jpg | https://blacknet3d.com/api/library/download/001252 (login) |
| BN3D-001220 | Sonic tejido de estudio |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/sonic-tejido-de-estudio__BN3D-001220.jpg | https://blacknet3d.com/api/library/download/001220 (login) |
| BN3D-001219 | Super Sonic tejido a crochet |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/super-sonic-tejido-a-crochet__BN3D-001219.jpg | https://blacknet3d.com/api/library/download/001219 (login) |

### harry potter (15)

#### Not commercialisable: protected brand (15)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002640 | Harry Potter — Sin AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/08/harry-potter-sin-ams__BN3D-002640.jpg | https://blacknet3d.com/api/library/download/002640 (login) |
| BN3D-001633 | Cabeza grande pequeña de Dobby de Harry Potter |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/cabeza-grande-pequena-de-dobby-de-harry-potter__BN3D-001633.jpg | https://blacknet3d.com/api/library/download/001633 (login) |
| BN3D-001632 | Little Big Head — Harry Potter |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/little-big-head-harry-potter__BN3D-001632.jpg | https://blacknet3d.com/api/library/download/001632 (login) |
| BN3D-001627 | Adorno navideño de Harry Potter |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/adorno-navideno-de-harry-potter__BN3D-001627.jpg | https://blacknet3d.com/api/library/download/001627 (login) |
| BN3D-001626 | Dobby Harry Potter |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/dobby-harry-potter__BN3D-001626.jpg | https://blacknet3d.com/api/library/download/001626 (login) |
| BN3D-001625 | Hogwarts Express Kit 2: vagón y plataforma |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/hogwarts-express-kit-2-vagon-y-plataforma__BN3D-001625.jpg | https://blacknet3d.com/api/library/download/001625 (login) |
| BN3D-001621 | Draco Malfoy estatua pre soportada |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/draco-malfoy-estatua-pre-soportada__BN3D-001621.jpg | https://blacknet3d.com/api/library/download/001621 (login) |
| BN3D-001620 | Dobby |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/dobby__BN3D-001620.jpg | https://blacknet3d.com/api/library/download/001620 (login) |
| BN3D-001617 | Lord Voldemort y Nagini |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/lord-voldemort-y-nagini__BN3D-001617.jpg | https://blacknet3d.com/api/library/download/001617 (login) |
| BN3D-001615 | Estatua de Harry Potter 330 mm |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/estatua-de-harry-potter-330-mm__BN3D-001615.jpg | https://blacknet3d.com/api/library/download/001615 (login) |
| BN3D-001591 | Dobby |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/dobby__BN3D-001591.jpg | https://blacknet3d.com/api/library/download/001591 (login) |
| BN3D-001590 | Ron Weasley y Scabbers |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/ron-weasley-y-scabbers__BN3D-001590.jpg | https://blacknet3d.com/api/library/download/001590 (login) |
| BN3D-001327 | Dobby multipart a escala 100% | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/dobby-multipart-a-escala-100__BN3D-001327.jpg | https://blacknet3d.com/api/library/download/001327 (login) |
| BN3D-001308 | Snape tejido multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/snape-tejido-multipart__BN3D-001308.jpg | https://blacknet3d.com/api/library/download/001308 (login) |
| BN3D-001239 | Hermione tejida multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/hermione-tejida-multipart__BN3D-001239.jpg | https://blacknet3d.com/api/library/download/001239 (login) |

### superheroes (13)

#### Not commercialisable: protected brand (13)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004133 | Varita mágica giratoria — Figuras del Capitán América |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-figuras-del-capitan-america__BN3D-004133.jpg | https://blacknet3d.com/api/library/download/004133 (login) |
| BN3D-003456 | Hulk Oldman |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/hulk-oldman__BN3D-003456.jpg | https://blacknet3d.com/api/library/download/003456 (login) |
| BN3D-003040 | Batman Light CWP multiparts | yes | No | https://blacknet3d.com/wp-content/uploads/2026/09/batman-light-cwp-multiparts__BN3D-003040.jpg | https://blacknet3d.com/api/library/download/003040 (login) |
| BN3D-002296 | Pikachu como Batman DC |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/pikachu-como-batman-dc__BN3D-002296.jpg | https://blacknet3d.com/api/library/download/002296 (login) |
| BN3D-002254 | Wile E. Coyote como Batman |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/wile-e-coyote-como-batman__BN3D-002254.jpg | https://blacknet3d.com/api/library/download/002254 (login) |
| BN3D-001846 | Spider-Man 22 cm |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spider-man-22-cm__BN3D-001846.jpg | https://blacknet3d.com/api/library/download/001846 (login) |
| BN3D-001743 | Llavero de Spiderman |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-de-spiderman__BN3D-001743.jpg | https://blacknet3d.com/api/library/download/001743 (login) |
| BN3D-001426 | Venom Chibi |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/venom-chibi__BN3D-001426.jpg | https://blacknet3d.com/api/library/download/001426 (login) |
| BN3D-001313 | Hulk tejido multipart | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/hulk-tejido-multipart__BN3D-001313.jpg | https://blacknet3d.com/api/library/download/001313 (login) |
| BN3D-001118 | Hulk No AMS | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/hulk-no-ams__BN3D-001118.jpg | https://blacknet3d.com/api/library/download/001118 (login) |
| BN3D-001103 | Miles Spiderman |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/miles-spiderman__BN3D-001103.jpg | https://blacknet3d.com/api/library/download/001103 (login) |
| BN3D-001050 | Soporte universal para control inspirado en Wolverine |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/soporte-universal-para-control-inspirado-en-wolverine__BN3D-001050.jpg | https://blacknet3d.com/api/library/download/001050 (login) |
| BN3D-000995 | Iron Man MK6 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/iron-man-mk6__BN3D-000995.jpg | https://blacknet3d.com/api/library/download/000995 (login) |

### minecraft (12)

#### Not commercialisable: protected brand (12)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003573 | Armadura de diamante de Minecraft |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/armadura-de-diamante-de-minecraft__BN3D-003573.jpg | https://blacknet3d.com/api/library/download/003573 (login) |
| BN3D-003329 | Máscara de Creeper tamaño adulto para Halloween |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/mascara-de-creeper-tamano-adulto-para-halloween__BN3D-003329.jpg | https://blacknet3d.com/api/library/download/003329 (login) |
| BN3D-002796 | Gafas de Sol Pixel de Minecraft |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/gafas-de-sol-pixel-de-minecraft__BN3D-002796.jpg | https://blacknet3d.com/api/library/download/002796 (login) |
| BN3D-002430 | Minecraft Clickers 2 — ¡Vaca, Cerdo, Esqueleto y más! |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/minecraft-clickers-2-vaca-cerdo-esqueleto-y-mas__BN3D-002430.jpg | https://blacknet3d.com/api/library/download/002430 (login) |
| BN3D-002429 | Minecraft Clickers TNT, Creeper, Ghast y más |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/minecraft-clickers-tnt-creeper-ghast-y-mas__BN3D-002429.jpg | https://blacknet3d.com/api/library/download/002429 (login) |
| BN3D-001679 | Minecraft Mando |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/minecraft-mando__BN3D-001679.jpg | https://blacknet3d.com/api/library/download/001679 (login) |
| BN3D-001494 | Steve de Jack Black (Minecraft Movie) |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/steve-de-jack-black-minecraft-movie__BN3D-001494.jpg | https://blacknet3d.com/api/library/download/001494 (login) |
| BN3D-000888 | Candy Creeper Pug — dispensador de caramelos |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/candy-creeper-pug-dispensador-de-caramelos__BN3D-000888.jpg | https://blacknet3d.com/api/library/download/000888 (login) |
| BN3D-000884 | Minecraft Antorcha |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/minecraft-antorcha__BN3D-000884.jpg | https://blacknet3d.com/api/library/download/000884 (login) |
| BN3D-000337 | Llavero Corazón Pixelado — Minecraft |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/minecraft-heart-key-clicker__BN3D-000337.jpg | https://blacknet3d.com/api/library/download/000337 (login) |
| BN3D-000310 | Llavero Creeper — Minecraft |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/creeper-keychain__BN3D-000310.jpg | https://blacknet3d.com/api/library/download/000310 (login) |
| BN3D-000296 | Kit Card de Herramientas de Minecraft — Minecraft |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/minecraft-tools-kit__BN3D-000296.jpg | https://blacknet3d.com/api/library/download/000296 (login) |

### los simpsons (11)

#### Commercialisable candidates: To verify (4)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004289 | Homer Parca de Halloween |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/homer-parca-de-halloween__BN3D-004289.jpg | https://blacknet3d.com/api/library/download/004289 (login) |
| BN3D-004099 | Homero Vitruvio |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/homero-vitruvio__BN3D-004099.jpg | https://blacknet3d.com/api/library/download/004099 (login) |
| BN3D-003084 | Bart |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/bart__BN3D-003084.jpg | https://blacknet3d.com/api/library/download/003084 (login) |
| BN3D-002580 | Krusty |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/krusty__BN3D-002580.jpg | https://blacknet3d.com/api/library/download/002580 (login) |

#### Not commercialisable: protected brand (7)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003961 | Bart de Los Simpson |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/bart-de-los-simpson__BN3D-003961.jpg | https://blacknet3d.com/api/library/download/003961 (login) |
| BN3D-003960 | Colección de Los Simpsons |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/coleccion-de-los-simpsons__BN3D-003960.jpg | https://blacknet3d.com/api/library/download/003960 (login) |
| BN3D-003372 | He-Man x Los Simpson Nostálgico |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/he-man-x-los-simpson-nostalgico__BN3D-003372.jpg | https://blacknet3d.com/api/library/download/003372 (login) |
| BN3D-003165 | Posavasos de vidrio de Los Simpson |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/posavasos-de-vidrio-de-los-simpson__BN3D-003165.jpg | https://blacknet3d.com/api/library/download/003165 (login) |
| BN3D-003139 | Bart Simpson Urban |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/bart-simpson-urban__BN3D-003139.jpg | https://blacknet3d.com/api/library/download/003139 (login) |
| BN3D-003138 | Bart Diablo — Los Simpson |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/bart-diablo-los-simpson__BN3D-003138.jpg | https://blacknet3d.com/api/library/download/003138 (login) |
| BN3D-002081 | Los Simpson: sala de estar |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/los-simpson-sala-de-estar__BN3D-002081.jpg | https://blacknet3d.com/api/library/download/002081 (login) |

### futbol (9)

#### Commercialisable candidates: To verify (7)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003093 | Cr7 Final |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/cr7-final__BN3D-003093.jpg | https://blacknet3d.com/api/library/download/003093 (login) |
| BN3D-002884 | Cristiano Ronaldo, Copa del Mundo, Capitán de Port |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/cristiano-ronaldo-copa-del-mundo-capitan-de-port__BN3D-002884.jpg | https://blacknet3d.com/api/library/download/002884 (login) |
| BN3D-001445 | The Snack Arena — Plato estadio de fútbol |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/the-snack-arena-plato-estadio-de-futbol__BN3D-001445.jpg | https://blacknet3d.com/api/library/download/001445 (login) |
| BN3D-001185 | Porta Figuritas Copa del Mundo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/porta-figuritas-copa-del-mundo__BN3D-001185.jpg | https://blacknet3d.com/api/library/download/001185 (login) |
| BN3D-001053 | Haaland Buu |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/haaland-buu__BN3D-001053.jpg | https://blacknet3d.com/api/library/download/001053 (login) |
| BN3D-000314 | Llavero Estadio de Independiente — Club Atlético Independiente |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-llaveros-de-clubes-de-futbol-argentinos__BN3D-000314.jpg | https://blacknet3d.com/api/library/download/000314 (login) |
| BN3D-000209 | Estadio La Bombonera — Boca Juniors |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/la-bombonera__BN3D-000209.jpg | https://blacknet3d.com/api/library/download/000209 (login) |

#### Not commercialisable: protected brand (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001342 | Mario Brasil v2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mario-brasil-v2__BN3D-001342.jpg | https://blacknet3d.com/api/library/download/001342 (login) |
| BN3D-000168 | Mario Futbol Selecciones — Super Mario |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mario-futbol__BN3D-000168.jpg | https://blacknet3d.com/api/library/download/000168 (login) |

### figuras (8)

#### Commercialisable candidates: To verify (5)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003626 | Chucky – Muñeco The Not So Good Guy sin AMS, multiparte | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/chucky-muneco-the-not-so-good-guy-sin-ams-multiparte__BN3D-003626.jpg | https://blacknet3d.com/api/library/download/003626 (login) |
| BN3D-002818 | Gwen Stacy |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/gwen-stacy__BN3D-002818.jpg | https://blacknet3d.com/api/library/download/002818 (login) |
| BN3D-001619 | Dumbledor 340 mm |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dumbledor-340-mm__BN3D-001619.jpg | https://blacknet3d.com/api/library/download/001619 (login) |
| BN3D-001364 | Dragón Blanco de Ojos Azules |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dragon-blanco-de-ojos-azules__BN3D-001364.jpg | https://blacknet3d.com/api/library/download/001364 (login) |
| BN3D-001174 | Sagitario final |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sagitario-final__BN3D-001174.jpg | https://blacknet3d.com/api/library/download/001174 (login) |

#### Not commercialisable: protected brand (3)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003374 | Superman figura modular |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/superman-figura-modular__BN3D-003374.jpg | https://blacknet3d.com/api/library/download/003374 (login) |
| BN3D-002421 | Goku SSJ3 de Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/goku-ssj3-de-dragon-ball__BN3D-002421.jpg | https://blacknet3d.com/api/library/download/002421 (login) |
| BN3D-001272 | Labubu Luffy |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/labubu-luffy__BN3D-001272.jpg | https://blacknet3d.com/api/library/download/001272 (login) |

### gta (8)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003528 | Trevor Philips Chaos No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/trevor-philips-chaos-no-ams__BN3D-003528.jpg | https://blacknet3d.com/api/library/download/003528 (login) |

#### Not commercialisable: protected brand (7)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003540 | GTA 6 Macca (No AMS-Multipart) | yes | No | https://blacknet3d.com/wp-content/uploads/2026/10/gta-6-macca-no-ams-multipart__BN3D-003540.jpg | https://blacknet3d.com/api/library/download/003540 (login) |
| BN3D-003485 | GTA VI cover girl — busto gratis |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/gta-vi-cover-girl-busto-gratis__BN3D-003485.jpg | https://blacknet3d.com/api/library/download/003485 (login) |
| BN3D-003227 | Raul Batista de GTA 6 |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/raul-batista-de-gta-6__BN3D-003227.jpg | https://blacknet3d.com/api/library/download/003227 (login) |
| BN3D-003019 | GTA 6 pack 1 |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/gta-6-pack-1__BN3D-003019.jpg | https://blacknet3d.com/api/library/download/003019 (login) |
| BN3D-002493 | GTA VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/gta-vi__BN3D-002493.jpg | https://blacknet3d.com/api/library/download/002493 (login) |
| BN3D-002482 | Lucia Caminos de GTA 6 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/lucia-caminos-de-gta-6__BN3D-002482.jpg | https://blacknet3d.com/api/library/download/002482 (login) |
| BN3D-001025 | Chica de portada de GTA VI |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/chica-de-portada-de-gta-vi__BN3D-001025.jpg | https://blacknet3d.com/api/library/download/001025 (login) |

### one-piece (8)

#### Commercialisable candidates: To verify (4)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003240 | Monster Nami |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/monster-nami__BN3D-003240.jpg | https://blacknet3d.com/api/library/download/003240 (login) |
| BN3D-003065 | Fanart de Nami de 33 cm de altura |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/fanart-de-nami-de-33-cm-de-altura__BN3D-003065.jpg | https://blacknet3d.com/api/library/download/003065 (login) |
| BN3D-002127 | Nami |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/nami__BN3D-002127.jpg | https://blacknet3d.com/api/library/download/002127 (login) |
| BN3D-001236 | Jinbe tejido multipart completo | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/jinbe-tejido-multipart-completo__BN3D-001236.jpg | https://blacknet3d.com/api/library/download/001236 (login) |

#### Not commercialisable: protected brand (4)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000637 | Tony Tony Chopper — Cara en la ventana |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/tony-tony-chopper-cara-na-janela-stls__BN3D-000637.jpg | https://blacknet3d.com/api/library/download/000637 (login) |
| BN3D-000329 | Llavero Emblemas One Piece x5 — One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-one-piece-keychains__BN3D-000329.jpg | https://blacknet3d.com/api/library/download/000329 (login) |
| BN3D-000224 | Pack de imanes Jolly Roger de One Piece — One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/one-piece-magnet-pack__BN3D-000224.jpg | https://blacknet3d.com/api/library/download/000224 (login) |
| BN3D-000165 | Zoro Diorama — One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/zoro-diorama-detailed__BN3D-000165.jpg | https://blacknet3d.com/api/library/download/000165 (login) |

### dragonball (8)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001114 | Jiren a plena potencia |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jiren-a-plena-potencia__BN3D-001114.jpg | https://blacknet3d.com/api/library/download/001114 (login) |

#### Not commercialisable: protected brand (7)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001063 | Goku SSJ4 Blue MK |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/goku-ssj4-blue-mk__BN3D-001063.jpg | https://blacknet3d.com/api/library/download/001063 (login) |
| BN3D-001052 | Braun Haaland versión Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/braun-haaland-version-dragon-ball__BN3D-001052.jpg | https://blacknet3d.com/api/library/download/001052 (login) |
| BN3D-000207 | Goku Super Saiyan 2 — Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/son-goku-ssj2-ssj3__BN3D-000207.jpg | https://blacknet3d.com/api/library/download/000207 (login) |
| BN3D-000206 | Gohan Gran Saiyaman — Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/son-gohan-gran-saiyaman__BN3D-000206.jpg | https://blacknet3d.com/api/library/download/000206 (login) |
| BN3D-000205 | Goku Black — Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/black-goku__BN3D-000205.jpg | https://blacknet3d.com/api/library/download/000205 (login) |
| BN3D-000195 | Goku Niño en Nube Voladora — Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/goku-in-the-cloud-sculpture__BN3D-000195.jpg | https://blacknet3d.com/api/library/download/000195 (login) |
| BN3D-000180 | Amigurumi Majin Buu Amigurumi — Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/majin-buu-gordo-croche-21cm__BN3D-000180.jpg | https://blacknet3d.com/api/library/download/000180 (login) |

### sanrio (7)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001125 | Kuromi tejido multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/kuromi-tejido-multipart__BN3D-001125.jpg | https://blacknet3d.com/api/library/download/001125 (login) |

#### Not commercialisable: protected brand (6)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002895 | Hello Kitty Jester |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/hello-kitty-jester__BN3D-002895.jpg | https://blacknet3d.com/api/library/download/002895 (login) |
| BN3D-002894 | Hello Kitty bailarina |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/hello-kitty-bailarina__BN3D-002894.jpg | https://blacknet3d.com/api/library/download/002894 (login) |
| BN3D-002893 | Hello Kitty Diablo |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/hello-kitty-diablo__BN3D-002893.jpg | https://blacknet3d.com/api/library/download/002893 (login) |
| BN3D-002449 | Hello Kitty — Clicks antiestrés |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/hello-kitty-clicks-antiestres__BN3D-002449.jpg | https://blacknet3d.com/api/library/download/002449 (login) |
| BN3D-002321 | Hello Kitty |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/hello-kitty__BN3D-002321.jpg | https://blacknet3d.com/api/library/download/002321 (login) |
| BN3D-001143 | Hello Kitty Popfunko |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/hello-kitty-popfunko__BN3D-001143.jpg | https://blacknet3d.com/api/library/download/001143 (login) |

### teenage-mutant-ninja-turtles (7)

#### Commercialisable candidates: To verify (7)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002608 | Michelangelo de Tortugas Ninja |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/michelangelo-de-tortugas-ninja__BN3D-002608.jpg | https://blacknet3d.com/api/library/download/002608 (login) |
| BN3D-002607 | Raffaello sin AMS de Tortugas Ninja | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/raffaello-sin-ams-de-tortugas-ninja__BN3D-002607.jpg | https://blacknet3d.com/api/library/download/002607 (login) |
| BN3D-002606 | Donatello — No AMS — Tortugas Ninja | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/donatello-no-ams-tortugas-ninja__BN3D-002606.jpg | https://blacknet3d.com/api/library/download/002606 (login) |
| BN3D-002605 | Leonardo — Sin AMS — Tortugas Ninja | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/leonardo-sin-ams-tortugas-ninja__BN3D-002605.jpg | https://blacknet3d.com/api/library/download/002605 (login) |
| BN3D-000201 | Raphael — Teenage Mutant Ninja Turtles |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/raphael__BN3D-000201.jpg | https://blacknet3d.com/api/library/download/000201 (login) |
| BN3D-000199 | Figura Chibi de Leonardo — Teenage Mutant Ninja Turtles |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/squirtle-leonardo__BN3D-000199.jpg | https://blacknet3d.com/api/library/download/000199 (login) |
| BN3D-000198 | Donatello Chibi — Teenage Mutant Ninja Turtles |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/squirtle-donatello__BN3D-000198.jpg | https://blacknet3d.com/api/library/download/000198 (login) |

### gatos (7)

#### Commercialisable candidates: To verify (7)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000292 | Adorno Colgante de Gatos Apilados |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cat-pile__BN3D-000292.jpg | https://blacknet3d.com/api/library/download/000292 (login) |
| BN3D-000242 | Llavero Mochila Corazón con Gato Persa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sweetheart-persian-cat__BN3D-000242.jpg | https://blacknet3d.com/api/library/download/000242 (login) |
| BN3D-000241 | Llavero Gato Turkish Angora en consola portátil |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/player-pack-turkish-angora__BN3D-000241.jpg | https://blacknet3d.com/api/library/download/000241 (login) |
| BN3D-000240 | Llavero Gato Maine Coon Astronauta |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/maine-coon__BN3D-000240.jpg | https://blacknet3d.com/api/library/download/000240 (login) |
| BN3D-000239 | Llavero Gatito Siamés en Mochila |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cuddle-pack-siamese__BN3D-000239.jpg | https://blacknet3d.com/api/library/download/000239 (login) |
| BN3D-000238 | Llavero Gato British Shorthair en Mochila Cápsula |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/everyday-pack-british-shorthair__BN3D-000238.jpg | https://blacknet3d.com/api/library/download/000238 (login) |
| BN3D-000236 | Llavero Gato Atigrado en Mochila |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/urban-pack-tabby__BN3D-000236.jpg | https://blacknet3d.com/api/library/download/000236 (login) |

### deportes (6)

#### Commercialisable candidates: To verify (5)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003404 | Michael Jordan |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/michael-jordan__BN3D-003404.jpg | https://blacknet3d.com/api/library/download/003404 (login) |
| BN3D-001716 | Medalla del Mundial |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/medalla-del-mundial__BN3D-001716.jpg | https://blacknet3d.com/api/library/download/001716 (login) |
| BN3D-001705 | Trofeo de la Copa del Mundo FIFA |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/trofeo-de-la-copa-del-mundo-fifa__BN3D-001705.jpg | https://blacknet3d.com/api/library/download/001705 (login) |
| BN3D-001684 | Llavero de Messi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-de-messi__BN3D-001684.jpg | https://blacknet3d.com/api/library/download/001684 (login) |
| BN3D-001182 | Messi levantando la Copa del Mundo — Colección Z-Minis de fútbol |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/messi-levantando-la-copa-del-mundo-coleccion-z-minis-de-futbol__BN3D-001182.jpg | https://blacknet3d.com/api/library/download/001182 (login) |

#### Not commercialisable: protected brand (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004437 | Big Show — Bugs Bunny |  | No | https://blacknet3d.com/wp-content/uploads/2026/12/big-show-bugs-bunny__BN3D-004437.jpg | https://blacknet3d.com/api/library/download/004437 (login) |

### figuras personajes (6)

#### Commercialisable candidates: To verify (4)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003669 | Raph fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/10/raph-fan-art-no-ams-multiparts__BN3D-003669.jpg | https://blacknet3d.com/api/library/download/003669 (login) |
| BN3D-003608 | Sally tamaño real (El extraño mundo de Jack) |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/sally-tamano-real-el-extrano-mundo-de-jack__BN3D-003608.jpg | https://blacknet3d.com/api/library/download/003608 (login) |
| BN3D-003590 | Tao Pai Pai |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/tao-pai-pai__BN3D-003590.jpg | https://blacknet3d.com/api/library/download/003590 (login) |
| BN3D-002387 | Vasos de Eric con gorro |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/vasos-de-eric-con-gorro__BN3D-002387.jpg | https://blacknet3d.com/api/library/download/002387 (login) |

#### Not commercialisable: protected brand (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003932 | Ace Kid — One Piece |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/ace-kid-one-piece__BN3D-003932.jpg | https://blacknet3d.com/api/library/download/003932 (login) |
| BN3D-002298 | Piccolo Dragon Ball |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/piccolo-dragon-ball__BN3D-002298.jpg | https://blacknet3d.com/api/library/download/002298 (login) |

### looney (6)

#### Commercialisable candidates: To verify (6)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003450 | Road Runner chibi tejido fan art multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/road-runner-chibi-tejido-fan-art-multiparts__BN3D-003450.jpg | https://blacknet3d.com/api/library/download/003450 (login) |
| BN3D-002301 | Pato Lucas |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pato-lucas__BN3D-002301.jpg | https://blacknet3d.com/api/library/download/002301 (login) |
| BN3D-002293 | Piolín |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/piolin__BN3D-002293.jpg | https://blacknet3d.com/api/library/download/002293 (login) |
| BN3D-002248 | Pato Lucas el Nadador |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/pato-lucas-el-nadador__BN3D-002248.jpg | https://blacknet3d.com/api/library/download/002248 (login) |
| BN3D-002143 | Road Runner Peaky Blinders Edition: El jefe del sindicado del desierto |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/road-runner-peaky-blinders-edition-el-jefe-del-sindicado-del-desierto__BN3D-002143.jpg | https://blacknet3d.com/api/library/download/002143 (login) |
| BN3D-001077 | Pato Lucas |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pato-lucas__BN3D-001077.jpg | https://blacknet3d.com/api/library/download/001077 (login) |

### avatar (6)

#### Commercialisable candidates: To verify (6)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003448 | Toph Beifong figura de acción colorida multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/toph-beifong-figura-de-accion-colorida-multipartes__BN3D-003448.jpg | https://blacknet3d.com/api/library/download/003448 (login) |
| BN3D-003447 | Aang cortado con todas las piezas final |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/aang-cortado-con-todas-las-piezas-final__BN3D-003447.jpg | https://blacknet3d.com/api/library/download/003447 (login) |
| BN3D-002217 | Aang Airbender |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/aang-airbender__BN3D-002217.jpg | https://blacknet3d.com/api/library/download/002217 (login) |
| BN3D-001747 | Aang de Avatar |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/aang-de-avatar__BN3D-001747.jpg | https://blacknet3d.com/api/library/download/001747 (login) |
| BN3D-001132 | Avatar Aang, el último maestro del aire |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/avatar-aang-el-ultimo-maestro-del-aire__BN3D-001132.jpg | https://blacknet3d.com/api/library/download/001132 (login) |
| BN3D-000317 | Flexy Appa — Avatar |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-appa-ams-stls__BN3D-000317.jpg | https://blacknet3d.com/api/library/download/000317 (login) |

### street fighter (6)

#### Commercialisable candidates: To verify (6)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003427 | Ken fan art (No AMS-Multipart) Street Fighter | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/ken-fan-art-no-ams-multipart-street-fighter__BN3D-003427.jpg | https://blacknet3d.com/api/library/download/003427 (login) |
| BN3D-003425 | Ryu Fan Art No AMS Multipart Street Fighter | yes | To | https://blacknet3d.com/wp-content/uploads/2026/09/ryu-fan-art-no-ams-multipart-street-fighter__BN3D-003425.jpg | https://blacknet3d.com/api/library/download/003425 (login) |
| BN3D-003263 | Chibi Cammy |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/chibi-cammy__BN3D-003263.jpg | https://blacknet3d.com/api/library/download/003263 (login) |
| BN3D-002469 | Menat de Street Fighter V |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/menat-de-street-fighter-v__BN3D-002469.jpg | https://blacknet3d.com/api/library/download/002469 (login) |
| BN3D-002190 | Chun-Li |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/chun-li__BN3D-002190.jpg | https://blacknet3d.com/api/library/download/002190 (login) |
| BN3D-001352 | Kyo Kusanagi fan art No AMS multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/kyo-kusanagi-fan-art-no-ams-multiparts__BN3D-001352.jpg | https://blacknet3d.com/api/library/download/001352 (login) |

### friends (6)

#### Commercialisable candidates: To verify (6)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000583 | Chandler Bing — Friends |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chandler__BN3D-000583.jpg | https://blacknet3d.com/api/library/download/000583 (login) |
| BN3D-000582 | Monica Geller — Friends |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/monica__BN3D-000582.jpg | https://blacknet3d.com/api/library/download/000582 (login) |
| BN3D-000581 | Phoebe Buffay — Friends |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/phoebe-buffay__BN3D-000581.jpg | https://blacknet3d.com/api/library/download/000581 (login) |
| BN3D-000580 | Joey Tribbiani — Friends |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/joey-tribbiani__BN3D-000580.jpg | https://blacknet3d.com/api/library/download/000580 (login) |
| BN3D-000579 | Rachel Green — Friends |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rachel__BN3D-000579.jpg | https://blacknet3d.com/api/library/download/000579 (login) |
| BN3D-000578 | Ross Geller — Friends |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/ross__BN3D-000578.jpg | https://blacknet3d.com/api/library/download/000578 (login) |

### juegos de mesa (5)

#### Commercialisable candidates: To verify (5)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002847 | Kit de carrera con tapas de botella para juego de mesa DIY |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/kit-de-carrera-con-tapas-de-botella-para-juego-de-mesa-diy__BN3D-002847.jpg | https://blacknet3d.com/api/library/download/002847 (login) |
| BN3D-002119 | Juego de mesa Cuatro en raya |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/juego-de-mesa-cuatro-en-raya__BN3D-002119.jpg | https://blacknet3d.com/api/library/download/002119 (login) |
| BN3D-001859 | Twin Fate Torre de dados |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/twin-fate-torre-de-dados__BN3D-001859.jpg | https://blacknet3d.com/api/library/download/001859 (login) |
| BN3D-001858 | Torre de dados Dragon Watch |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/torre-de-dados-dragon-watch__BN3D-001858.jpg | https://blacknet3d.com/api/library/download/001858 (login) |
| BN3D-001857 | Torre de dados Gargoyles Roost |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/torre-de-dados-gargoyles-roost__BN3D-001857.jpg | https://blacknet3d.com/api/library/download/001857 (login) |

### harry-potter (5)

#### Commercialisable candidates: To verify (5)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001631 | Little Big Head Ron Weasley |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/little-big-head-ron-weasley__BN3D-001631.jpg | https://blacknet3d.com/api/library/download/001631 (login) |
| BN3D-001630 | Little Big Head Hermione |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/little-big-head-hermione__BN3D-001630.jpg | https://blacknet3d.com/api/library/download/001630 (login) |
| BN3D-001628 | Varita completa de Dumbledore |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/varita-completa-de-dumbledore__BN3D-001628.jpg | https://blacknet3d.com/api/library/download/001628 (login) |
| BN3D-001321 | Dobby tejido multipart 100% escala | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/dobby-tejido-multipart-100-escala__BN3D-001321.jpg | https://blacknet3d.com/api/library/download/001321 (login) |
| BN3D-001300 | Draco Malfoy tejido multipartes | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/draco-malfoy-tejido-multipartes__BN3D-001300.jpg | https://blacknet3d.com/api/library/download/001300 (login) |

### fantasia (4)

#### Commercialisable candidates: To verify (4)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004144 | Varita mágica giratoria de unicornio |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-unicornio__BN3D-004144.jpg | https://blacknet3d.com/api/library/download/004144 (login) |
| BN3D-004042 | Boleira unicornio |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/boleira-unicornio__BN3D-004042.jpg | https://blacknet3d.com/api/library/download/004042 (login) |
| BN3D-003289 | Reina elfa |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/reina-elfa__BN3D-003289.jpg | https://blacknet3d.com/api/library/download/003289 (login) |
| BN3D-002109 | Time Wizard multipart sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/time-wizard-multipart-sin-ams__BN3D-002109.jpg | https://blacknet3d.com/api/library/download/002109 (login) |

### scooby-doo (4)

#### Commercialisable candidates: To verify (4)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003490 | Scooby-Doo y Shaggy con Scrappy-Doo en escenario de cementerio |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/scooby-doo-y-shaggy-con-scrappy-doo-en-escenario-de-cementerio__BN3D-003490.jpg | https://blacknet3d.com/api/library/download/003490 (login) |
| BN3D-002279 | Scooby-Doo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/scooby-doo__BN3D-002279.jpg | https://blacknet3d.com/api/library/download/002279 (login) |
| BN3D-001354 | Scooby Doo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/scooby-doo__BN3D-001354.jpg | https://blacknet3d.com/api/library/download/001354 (login) |
| BN3D-001351 | Scooby Doo |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/scooby-doo__BN3D-001351.jpg | https://blacknet3d.com/api/library/download/001351 (login) |

### bluey (4)

#### Commercialisable candidates: To verify (3)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003086 | Bluey |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/bluey__BN3D-003086.jpg | https://blacknet3d.com/api/library/download/003086 (login) |
| BN3D-002386 | Vasos de Bluey y Bingo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/vasos-de-bluey-y-bingo__BN3D-002386.jpg | https://blacknet3d.com/api/library/download/002386 (login) |
| BN3D-001433 | Bluey de tamaño real |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bluey-de-tamano-real__BN3D-001433.jpg | https://blacknet3d.com/api/library/download/001433 (login) |

#### Not commercialisable: protected brand (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001434 | Bluey marioneta articulada |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/bluey-marioneta-articulada__BN3D-001434.jpg | https://blacknet3d.com/api/library/download/001434 (login) |

### jujutsu-kaisen (4)

#### Commercialisable candidates: To verify (4)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002934 | Cráneo Gojo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/craneo-gojo__BN3D-002934.jpg | https://blacknet3d.com/api/library/download/002934 (login) |
| BN3D-002924 | Satoru Gojo chibi multipartes sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/satoru-gojo-chibi-multipartes-sin-ams__BN3D-002924.jpg | https://blacknet3d.com/api/library/download/002924 (login) |
| BN3D-002448 | Jujutsu Kaisen — Clickers Inquietos |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/jujutsu-kaisen-clickers-inquietos__BN3D-002448.jpg | https://blacknet3d.com/api/library/download/002448 (login) |
| BN3D-001293 | Gojo tejido multiparte | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/gojo-tejido-multiparte__BN3D-001293.jpg | https://blacknet3d.com/api/library/download/001293 (login) |

### motos (4)

#### Commercialisable candidates: To verify (4)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002885 | Moto Ghost Riders |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/moto-ghost-riders__BN3D-002885.jpg | https://blacknet3d.com/api/library/download/002885 (login) |
| BN3D-000751 | Harley Davidson custom |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/harley-davidson-custom__BN3D-000751.jpg | https://blacknet3d.com/api/library/download/000751 (login) |
| BN3D-000735 | Motocicleta eléctrica realista edición dorada lista para juego y VR de bajo polígono |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/realistic-electric-motorcycle-gold-edition-game-and-vr-ready-low__BN3D-000735.jpg | https://blacknet3d.com/api/library/download/000735 (login) |
| BN3D-000226 | Llavero de Cadena de Rodillo para Moto |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-motorcycle-chain__BN3D-000226.jpg | https://blacknet3d.com/api/library/download/000226 (login) |

### tom-y-jerry (4)

#### Commercialisable candidates: To verify (4)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002259 | Tom y Jerry |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/tom-y-jerry__BN3D-002259.jpg | https://blacknet3d.com/api/library/download/002259 (login) |
| BN3D-001769 | Tom y Jerry |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tom-y-jerry__BN3D-001769.jpg | https://blacknet3d.com/api/library/download/001769 (login) |
| BN3D-001763 | Tom y Jerry Decoración de pared con agujero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/tom-y-jerry-decoracion-de-pared-con-agujero__BN3D-001763.jpg | https://blacknet3d.com/api/library/download/001763 (login) |
| BN3D-000248 | Llavero Mini Flexi Tom con corazón — Tom y Jerry |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-tom-heart-hands-final-cats3d-studio__BN3D-000248.jpg | https://blacknet3d.com/api/library/download/000248 (login) |

### my hero academia (4)

#### Commercialisable candidates: To verify (4)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002200 | My Hero Academia — Nana |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/my-hero-academia-nana__BN3D-002200.jpg | https://blacknet3d.com/api/library/download/002200 (login) |
| BN3D-002196 | Himiko de My Hero Academia |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/himiko-de-my-hero-academia__BN3D-002196.jpg | https://blacknet3d.com/api/library/download/002196 (login) |
| BN3D-002195 | Shigaraki de My Hero Academia |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/shigaraki-de-my-hero-academia__BN3D-002195.jpg | https://blacknet3d.com/api/library/download/002195 (login) |
| BN3D-002194 | Todoroki — My Hero Academia |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/todoroki-my-hero-academia__BN3D-002194.jpg | https://blacknet3d.com/api/library/download/002194 (login) |

### roblox (4)

#### Commercialisable candidates: To verify (4)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001545 | Roblox Flexi Combo 1 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/roblox-flexi-combo-1__BN3D-001545.jpg | https://blacknet3d.com/api/library/download/001545 (login) |
| BN3D-001544 | ROBLOX Flexi — Combo 4 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/roblox-flexi-combo-4__BN3D-001544.jpg | https://blacknet3d.com/api/library/download/001544 (login) |
| BN3D-001543 | Roblox Flexi — Combo 3 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/roblox-flexi-combo-3__BN3D-001543.jpg | https://blacknet3d.com/api/library/download/001543 (login) |
| BN3D-000316 | Llavero Roblox Personaje Nena — Roblox |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/roblox-nena__BN3D-000316.jpg | https://blacknet3d.com/api/library/download/000316 (login) |

### simpson (4)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000939 | Lapicero Homero |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/lapicero-homero__BN3D-000939.jpg | https://blacknet3d.com/api/library/download/000939 (login) |

#### Not commercialisable: protected brand (3)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000338 | Llavero Pez de Tres Ojos — The Simpsons |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/three-eye-fish__BN3D-000338.jpg | https://blacknet3d.com/api/library/download/000338 (login) |
| BN3D-000301 | Llavero Bart Simpson — The Simpsons |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-bart__BN3D-000301.jpg | https://blacknet3d.com/api/library/download/000301 (login) |
| BN3D-000221 | Llavero Familia Simpson — The Simpsons |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/llavero-the-simpsons-keychains__BN3D-000221.jpg | https://blacknet3d.com/api/library/download/000221 (login) |

### vehiculos (3)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003383 | Frente de Camaro |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/frente-de-camaro__BN3D-003383.jpg | https://blacknet3d.com/api/library/download/003383 (login) |

#### Not commercialisable: protected brand (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004339 | Coche GTA VI al atardecer inserto frontal para PS5 |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/coche-gta-vi-al-atardecer-inserto-frontal-para-ps5__BN3D-004339.jpg | https://blacknet3d.com/api/library/download/004339 (login) |
| BN3D-004174 | GTA VI ’95 Grotti Cheetah retro supercar |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/gta-vi-95-grotti-cheetah-retro-supercar__BN3D-004174.jpg | https://blacknet3d.com/api/library/download/004174 (login) |

### looney tunes (3)

#### Commercialisable candidates: To verify (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004136 | Varita mágica giratoria de Piolín |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/varita-magica-giratoria-de-piolin__BN3D-004136.jpg | https://blacknet3d.com/api/library/download/004136 (login) |
| BN3D-001781 | Daffy Duck el mago |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/daffy-duck-el-mago__BN3D-001781.jpg | https://blacknet3d.com/api/library/download/001781 (login) |

#### Not commercialisable: protected brand (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002579 | Bugs Bunny kawaii |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/bugs-bunny-kawaii__BN3D-002579.jpg | https://blacknet3d.com/api/library/download/002579 (login) |

### bleach (3)

#### Commercialisable candidates: To verify (3)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003695 | Todo Ichigo |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/todo-ichigo__BN3D-003695.jpg | https://blacknet3d.com/api/library/download/003695 (login) |
| BN3D-003170 | Ichigo Kurosaki |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/ichigo-kurosaki__BN3D-003170.jpg | https://blacknet3d.com/api/library/download/003170 (login) |
| BN3D-002932 | Cráneo Ichigo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/craneo-ichigo__BN3D-002932.jpg | https://blacknet3d.com/api/library/download/002932 (login) |

### transformers (3)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003561 | Casco de Optimus Prime |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/casco-de-optimus-prime__BN3D-003561.jpg | https://blacknet3d.com/api/library/download/003561 (login) |

#### Not commercialisable: protected brand (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003129 | Transformers: Beast Wars — Optimus Prima |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/transformers-beast-wars-optimus-prima__BN3D-003129.jpg | https://blacknet3d.com/api/library/download/003129 (login) |
| BN3D-001643 | Optimus Prime — Transformers |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/optimus-prime-transformers__BN3D-001643.jpg | https://blacknet3d.com/api/library/download/001643 (login) |

### zelda (3)

#### Not commercialisable: protected brand (3)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003295 | Máscara de Majora Moon |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/mascara-de-majora-moon__BN3D-003295.jpg | https://blacknet3d.com/api/library/download/003295 (login) |
| BN3D-001282 | Zelda tejido multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/zelda-tejido-multipartes__BN3D-001282.jpg | https://blacknet3d.com/api/library/download/001282 (login) |
| BN3D-001137 | Espada Maestra deteriorada de TOTK |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/espada-maestra-deteriorada-de-totk__BN3D-001137.jpg | https://blacknet3d.com/api/library/download/001137 (login) |

### south-park (3)

#### Commercialisable candidates: To verify (3)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003283 | South Park |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/south-park__BN3D-003283.jpg | https://blacknet3d.com/api/library/download/003283 (login) |
| BN3D-000170 | Stan Marsh — South Park |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/stan__BN3D-000170.jpg | https://blacknet3d.com/api/library/download/000170 (login) |
| BN3D-000169 | Kenny McCormick — South Park |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kenny__BN3D-000169.jpg | https://blacknet3d.com/api/library/download/000169 (login) |

### videojuegos (3)

#### Not commercialisable: protected brand (3)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003108 | Mr Creeper |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/mr-creeper__BN3D-003108.jpg | https://blacknet3d.com/api/library/download/003108 (login) |
| BN3D-002537 | Mario asesino |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/mario-asesino__BN3D-002537.jpg | https://blacknet3d.com/api/library/download/002537 (login) |
| BN3D-001746 | Fizz de League of Legends |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/fizz-de-league-of-legends__BN3D-001746.jpg | https://blacknet3d.com/api/library/download/001746 (login) |

### basketball (3)

#### Commercialisable candidates: To verify (3)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003030 | Aro de básquet |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/aro-de-basquet__BN3D-003030.jpg | https://blacknet3d.com/api/library/download/003030 (login) |
| BN3D-002363 | Bug Bunny Basketball multiparts | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/bug-bunny-basketball-multiparts__BN3D-002363.jpg | https://blacknet3d.com/api/library/download/002363 (login) |
| BN3D-002323 | Set de juego de básquet |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/set-de-juego-de-basquet__BN3D-002323.jpg | https://blacknet3d.com/api/library/download/002323 (login) |

### spongebob (3)

#### Commercialisable candidates: To verify (3)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002665 | Gary — Sin AMS — Juguete de Bob Esponja | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/gary-sin-ams-juguete-de-bob-esponja__BN3D-002665.jpg | https://blacknet3d.com/api/library/download/002665 (login) |
| BN3D-002663 | Patricio Estrella sin AMS, juguete de Bob Esponja | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/patricio-estrella-sin-ams-juguete-de-bob-esponja__BN3D-002663.jpg | https://blacknet3d.com/api/library/download/002663 (login) |
| BN3D-002660 | Sr. Cangrejo — Sin AMS — Juguete de Bob Esponja — Figura de acción | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/sr-cangrejo-sin-ams-juguete-de-bob-esponja-figura-de-accion__BN3D-002660.jpg | https://blacknet3d.com/api/library/download/002660 (login) |

### demon slayer (3)

#### Commercialisable candidates: To verify (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002445 | Lámpara Demon Slayer |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-demon-slayer__BN3D-002445.jpg | https://blacknet3d.com/api/library/download/002445 (login) |
| BN3D-002433 | Lámpara LED de siluetas de Tanjiro |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-led-de-siluetas-de-tanjiro__BN3D-002433.jpg | https://blacknet3d.com/api/library/download/002433 (login) |

#### Not commercialisable: protected brand (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001274 | Rengoku tejido multipartes | yes | No | https://blacknet3d.com/wp-content/uploads/2026/07/rengoku-tejido-multipartes__BN3D-001274.jpg | https://blacknet3d.com/api/library/download/001274 (login) |

### my-hero-academia (3)

#### Commercialisable candidates: To verify (3)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002199 | My Hero Academia — Momo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/my-hero-academia-momo__BN3D-002199.jpg | https://blacknet3d.com/api/library/download/002199 (login) |
| BN3D-002198 | Bakugo |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/bakugo__BN3D-002198.jpg | https://blacknet3d.com/api/library/download/002198 (login) |
| BN3D-002193 | Tokoyami fan art de Boku no Hero Academia |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/tokoyami-fan-art-de-boku-no-hero-academia__BN3D-002193.jpg | https://blacknet3d.com/api/library/download/002193 (login) |

### pixar (3)

#### Commercialisable candidates: To verify (3)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001735 | WALL-E |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/wall-e__BN3D-001735.jpg | https://blacknet3d.com/api/library/download/001735 (login) |
| BN3D-001734 | Chibi Wall-e y Eve |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/chibi-wall-e-y-eve__BN3D-001734.jpg | https://blacknet3d.com/api/library/download/001734 (login) |
| BN3D-001518 | Alien Toy Story articulado multicolor | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/alien-toy-story-articulado-multicolor__BN3D-001518.jpg | https://blacknet3d.com/api/library/download/001518 (login) |

### attack-on-titan (3)

#### Commercialisable candidates: To verify (3)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001413 | Eren — Attack on Titan — Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/eren-attack-on-titan-chibi__BN3D-001413.jpg | https://blacknet3d.com/api/library/download/001413 (login) |
| BN3D-001288 | Eren tejido multipart | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/eren-tejido-multipart__BN3D-001288.jpg | https://blacknet3d.com/api/library/download/001288 (login) |
| BN3D-001287 | Attack Titan tejido multiparte | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/attack-titan-tejido-multiparte__BN3D-001287.jpg | https://blacknet3d.com/api/library/download/001287 (login) |

### star-wars (3)

#### Commercialisable candidates: To verify (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000685 | PLA N PA — Jawa Shy Guy |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pla-n-pa-jawa-shy-guy__BN3D-000685.jpg | https://blacknet3d.com/api/library/download/000685 (login) |
| BN3D-000658 | Mandalorian — Soporte para auriculares |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mandalorian-headphone-stand-zone__BN3D-000658.jpg | https://blacknet3d.com/api/library/download/000658 (login) |

#### Not commercialisable: protected brand (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000208 | Darth Vader Dañado — Star Wars |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/mini-darth-vader-obi-wan-edition__BN3D-000208.jpg | https://blacknet3d.com/api/library/download/000208 (login) |

### anime (2)

#### Not commercialisable: protected brand (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004061 | Blood Chains Ichigo |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/blood-chains-ichigo__BN3D-004061.jpg | https://blacknet3d.com/api/library/download/004061 (login) |
| BN3D-000635 | Sailor Moon — Mystic Mounts |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/sailor-moon-mystic-mounts-mas-fuego-3d-productions-sept-2025__BN3D-000635.jpg | https://blacknet3d.com/api/library/download/000635 (login) |

### fortnite (2)

#### Not commercialisable: protected brand (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003734 | Casco de Michelangelo de Fortnite |  | No | https://blacknet3d.com/wp-content/uploads/2026/11/casco-de-michelangelo-de-fortnite__BN3D-003734.jpg | https://blacknet3d.com/api/library/download/003734 (login) |
| BN3D-002806 | Fortnite Sonic sprite |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/fortnite-sonic-sprite__BN3D-002806.jpg | https://blacknet3d.com/api/library/download/002806 (login) |

### rick and morty (2)

#### Commercialisable candidates: To verify (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003458 | Funkos de Rick and Morty |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/funkos-de-rick-and-morty__BN3D-003458.jpg | https://blacknet3d.com/api/library/download/003458 (login) |
| BN3D-002103 | Rick Sanchez Lilypad Popcorn Bucket |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/rick-sanchez-lilypad-popcorn-bucket__BN3D-002103.jpg | https://blacknet3d.com/api/library/download/002103 (login) |

### street-fighter (2)

#### Commercialisable candidates: To verify (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003426 | Chun Li de Street Fighter |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/chun-li-de-street-fighter__BN3D-003426.jpg | https://blacknet3d.com/api/library/download/003426 (login) |
| BN3D-003287 | Chun Li en escala 1:9 |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/chun-li-en-escala-1-9__BN3D-003287.jpg | https://blacknet3d.com/api/library/download/003287 (login) |

### bob-esponja (2)

#### Commercialisable candidates: To verify (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003207 | Bob Esponja con traje |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/bob-esponja-con-traje__BN3D-003207.jpg | https://blacknet3d.com/api/library/download/003207 (login) |
| BN3D-002104 | Mr. Krabs |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/mr-krabs__BN3D-002104.jpg | https://blacknet3d.com/api/library/download/002104 (login) |

### anime manga (2)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001822 | Shadow X Itachi Multi Parts No AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/07/shadow-x-itachi-multi-parts-no-ams__BN3D-001822.jpg | https://blacknet3d.com/api/library/download/001822 (login) |

#### Not commercialisable: protected brand (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002223 | Monkey D. Luffy — Gear 5 Nika |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/monkey-d-luffy-gear-5-nika__BN3D-002223.jpg | https://blacknet3d.com/api/library/download/002223 (login) |

### rick-and-morty (2)

#### Commercialisable candidates: To verify (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001770 | Rick Morty |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/rick-morty__BN3D-001770.jpg | https://blacknet3d.com/api/library/download/001770 (login) |
| BN3D-001359 | Morty Smith Plato |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/morty-smith-plato__BN3D-001359.jpg | https://blacknet3d.com/api/library/download/001359 (login) |

### armas (2)

#### Commercialisable candidates: To verify (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001135 | Red Ranger Sword |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/red-ranger-sword__BN3D-001135.jpg | https://blacknet3d.com/api/library/download/001135 (login) |
| BN3D-000203 | Espada de Guerrero Multi Counters |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/fighter-s-sword-multi-counters__BN3D-000203.jpg | https://blacknet3d.com/api/library/download/000203 (login) |

### peliculas-y-series (2)

#### Commercialisable candidates: To verify (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000701 | Stay Puft 1.0 |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/stay-puft-1-0__BN3D-000701.jpg | https://blacknet3d.com/api/library/download/000701 (login) |
| BN3D-000666 | NightFury |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/nightfury__BN3D-000666.jpg | https://blacknet3d.com/api/library/download/000666 (login) |

### perros (2)

#### Commercialisable candidates: To verify (2)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000294 | Llavero perro Labrador |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/labrador__BN3D-000294.jpg | https://blacknet3d.com/api/library/download/000294 (login) |
| BN3D-000254 | Llavero Cavalier King Charles Spaniel |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cavalier-king-charles-spaniel__BN3D-000254.jpg | https://blacknet3d.com/api/library/download/000254 (login) |

### lord of the rings (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-004060 | El Señor de los Anillos: Torre de Orthanc, set de construcción |  | To | https://blacknet3d.com/wp-content/uploads/2026/11/el-senor-de-los-anillos-torre-de-orthanc-set-de-construccion__BN3D-004060.jpg | https://blacknet3d.com/api/library/download/004060 (login) |

### death-note (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003560 | Death Note Chibi |  | To | https://blacknet3d.com/wp-content/uploads/2026/10/death-note-chibi__BN3D-003560.jpg | https://blacknet3d.com/api/library/download/003560 (login) |

### fan art (1)

#### Not commercialisable: protected brand (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003517 | Stitch x Toothless |  | No | https://blacknet3d.com/wp-content/uploads/2026/10/stitch-x-toothless__BN3D-003517.jpg | https://blacknet3d.com/api/library/download/003517 (login) |

### fanart (1)

#### Not commercialisable: protected brand (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003076 | Harry Potter |  | No | https://blacknet3d.com/wp-content/uploads/2026/09/harry-potter__BN3D-003076.jpg | https://blacknet3d.com/api/library/download/003076 (login) |

### comics (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-003074 | Groot |  | To | https://blacknet3d.com/wp-content/uploads/2026/09/groot__BN3D-003074.jpg | https://blacknet3d.com/api/library/download/003074 (login) |

### hunter-x-hunter (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002935 | Cráneo de Hisoka |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/craneo-de-hisoka__BN3D-002935.jpg | https://blacknet3d.com/api/library/download/002935 (login) |

### bob esponja (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002662 | Sheldon J. Plankton — juguete de Bob Esponja |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/sheldon-j-plankton-juguete-de-bob-esponja__BN3D-002662.jpg | https://blacknet3d.com/api/library/download/002662 (login) |

### adventure-time (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002657 | Finn — Hora de Aventura — Figura de acción |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/finn-hora-de-aventura-figura-de-accion__BN3D-002657.jpg | https://blacknet3d.com/api/library/download/002657 (login) |

### terminator (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002642 | Terminator sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/terminator-sin-ams__BN3D-002642.jpg | https://blacknet3d.com/api/library/download/002642 (login) |

### lord-of-the-rings (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002641 | Sméagol — Sin AMS | yes | To | https://blacknet3d.com/wp-content/uploads/2026/08/smeagol-sin-ams__BN3D-002641.jpg | https://blacknet3d.com/api/library/download/002641 (login) |

### decoracion hogar (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002441 | Lámpara de gato para vela de té |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lampara-de-gato-para-vela-de-te__BN3D-002441.jpg | https://blacknet3d.com/api/library/download/002441 (login) |

### paw-patrol (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002384 | Zuma Paw Patrol vasos |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/zuma-paw-patrol-vasos__BN3D-002384.jpg | https://blacknet3d.com/api/library/download/002384 (login) |

### miniaturas (1)

#### Not commercialisable: protected brand (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002375 | Diorama de Venom y Spiderman V2 |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/diorama-de-venom-y-spiderman-v2__BN3D-002375.jpg | https://blacknet3d.com/api/library/download/002375 (login) |

### comics y superheroes (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002374 | Lady Deadpool |  | To | https://blacknet3d.com/wp-content/uploads/2026/08/lady-deadpool__BN3D-002374.jpg | https://blacknet3d.com/api/library/download/002374 (login) |

### figuras y personajes (1)

#### Not commercialisable: protected brand (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-002140 | Busto retrato de Spiderman |  | No | https://blacknet3d.com/wp-content/uploads/2026/08/busto-retrato-de-spiderman__BN3D-002140.jpg | https://blacknet3d.com/api/library/download/002140 (login) |

### personajes y franquicias (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001624 | Hogwarts Express Kit 1 — Locomotora de vapor |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/hogwarts-express-kit-1-locomotora-de-vapor__BN3D-001624.jpg | https://blacknet3d.com/api/library/download/001624 (login) |

### jurassic park (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001158 | Indominus Rex Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/indominus-rex-flexi__BN3D-001158.jpg | https://blacknet3d.com/api/library/download/001158 (login) |

### jurassic-park (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-001157 | Mini Indominus Rex Flexi |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/mini-indominus-rex-flexi__BN3D-001157.jpg | https://blacknet3d.com/api/library/download/001157 (login) |

### godzilla (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000986 | Casco Ranger de Godzilla Verde |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/casco-ranger-de-godzilla-verde__BN3D-000986.jpg | https://blacknet3d.com/api/library/download/000986 (login) |

### imanes (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000698 | PLA N PA — Boo Magnets |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/pla-n-pa-boo-magnets__BN3D-000698.jpg | https://blacknet3d.com/api/library/download/000698 (login) |

### game-of-thrones (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000656 | Game of Thrones — Soportes para auriculares — 3 opciones |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/game-of-thrones-headphone-stands-3-options-zone__BN3D-000656.jpg | https://blacknet3d.com/api/library/download/000656 (login) |

### cosplay (1)

#### Not commercialisable: protected brand (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000596 | Spiderman Becoming Venom Mask — Marvel |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/spiderman-becoming-venom-mask-marvel__BN3D-000596.jpg | https://blacknet3d.com/api/library/download/000596 (login) |

### tom-and-jerry (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000590 | Flexy Tom — Tom y Jerry |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-tom-tom-y-jerry__BN3D-000590.jpg | https://blacknet3d.com/api/library/download/000590 (login) |

### digimon (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000428 | O3dlab |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/o3dlab__BN3D-000428.jpg | https://blacknet3d.com/api/library/download/000428 (login) |

### fifa (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000355 | Clickers Copa Mundial 2026 — FIFA World Cup |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/fifa-world-cup-2026-clickers__BN3D-000355.jpg | https://blacknet3d.com/api/library/download/000355 (login) |

### abejas (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000353 | Clicker Bee Happy con abeja sonriente |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/bee-happy-clicker__BN3D-000353.jpg | https://blacknet3d.com/api/library/download/000353 (login) |

### hogar-y-organizacion (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000328 | Exhibidor de llaveros |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/exhibidor-de-llaveros__BN3D-000328.jpg | https://blacknet3d.com/api/library/download/000328 (login) |

### animales-prehistoricos (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000321 | Flexy Megalodón |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/flexy-megalodon-ams__BN3D-000321.jpg | https://blacknet3d.com/api/library/download/000321 (login) |

### peanuts (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000291 | Llaveros de Peanuts Bailando — Peanuts |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dancing-kids__BN3D-000291.jpg | https://blacknet3d.com/api/library/download/000291 (login) |

### momias (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000286 | Llavero Momia Fidget |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/malvin-fidget-mummy__BN3D-000286.jpg | https://blacknet3d.com/api/library/download/000286 (login) |

### zombis (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000285 | Llavero Jack the Fidget Zombie |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/jack-the-fidget-zombie__BN3D-000285.jpg | https://blacknet3d.com/api/library/download/000285 (login) |

### flork (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000275 | Pack de Llaveros Flork |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/llaveros-flork-parte-2__BN3D-000275.jpg | https://blacknet3d.com/api/library/download/000275 (login) |

### nintendo (1)

#### Not commercialisable: protected brand (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000273 | Llavero Game Boy — Nintendo |  | No | https://blacknet3d.com/wp-content/uploads/2026/07/game-boy__BN3D-000273.jpg | https://blacknet3d.com/api/library/download/000273 (login) |

### monos (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000252 | Llavero de Mono Tierno |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/cute-monkey__BN3D-000252.jpg | https://blacknet3d.com/api/library/download/000252 (login) |

### the-devil-wears-prada (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000229 | Set de llaveros The Devil Wears Prada — The Devil Wears Prada |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/the-devil-wears-prada__BN3D-000229.jpg | https://blacknet3d.com/api/library/download/000229 (login) |

### stanley (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000220 | Llavero Vaso Stanley con Asa |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/stanley-coqueteleira__BN3D-000220.jpg | https://blacknet3d.com/api/library/download/000220 (login) |

### aviones (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000202 | Placa Fighter Jets |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/fighter-jets__BN3D-000202.jpg | https://blacknet3d.com/api/library/download/000202 (login) |

### skeleton (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000190 | Esqueleto Bailarín |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/dancing-skeleton__BN3D-000190.jpg | https://blacknet3d.com/api/library/download/000190 (login) |

### mortal-kombat (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000182 | Figura Chibi de Sub-Zero — Mortal Kombat |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/sub-zero__BN3D-000182.jpg | https://blacknet3d.com/api/library/download/000182 (login) |

### spawn (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000181 | Figura de Spawn en pose de ataque — Spawn |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/spawn__BN3D-000181.jpg | https://blacknet3d.com/api/library/download/000181 (login) |

### garfield (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000167 | Figura de Odie — Garfield |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/odie__BN3D-000167.jpg | https://blacknet3d.com/api/library/download/000167 (login) |

### kpop (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000164 | Figura K-Pop Zoey estilo bloque |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kpop-zoey__BN3D-000164.jpg | https://blacknet3d.com/api/library/download/000164 (login) |

### kpop-demon-hunters (1)

#### Commercialisable candidates: To verify (1)

| ID | Title | Colour parts | Licence | Image | STL link |
|---|---|---|---|---|---|
| BN3D-000163 | Minifig de Rumi — Kpop |  | To | https://blacknet3d.com/wp-content/uploads/2026/07/kpop-rumi__BN3D-000163.jpg | https://blacknet3d.com/api/library/download/000163 (login) |
