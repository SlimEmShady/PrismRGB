## PrismRGB 2.0.0 · Windows x64

### English

- Reworked the lighting renderer around compiled palettes and LED positions, with reusable render buffers.
- Separated OpenRGB transport, G502 HID++ lighting control and Windows input tracking to make device handling easier to maintain and isolate failures.
- Improved device wake and reconnect handling, with repeated automated coverage for sleep and reconnect cycles.
- Split the Vue interface into focused components, pause hidden layout previews and improve state synchronization.
- Added on-demand CPU and memory usage for the Windows agent.

The Windows installer is unsigned.

### Français

- Moteur d’éclairage réorganisé autour de palettes et positions LED compilées, avec réutilisation des buffers de rendu.
- Transport OpenRGB, pilotage HID++ de la G502 et suivi des entrées Windows séparés pour faciliter la maintenance et isoler les défaillances.
- Reconnexion et réveil des périphériques améliorés, avec des tests automatisés répétés sur les cycles de veille et de reconnexion.
- Interface Vue découpée en composants dédiés, mise en pause de l’aperçu de disposition masqué et synchronisation de l’état améliorée.
- Affichage à la demande du CPU et de la mémoire utilisés par l’agent Windows.

L’installateur Windows n’est pas signé.
