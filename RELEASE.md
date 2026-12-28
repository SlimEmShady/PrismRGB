## PrismRGB 1.1.4 pour Windows x64

- Recherche des versions stables au démarrage, confirmation avant installation et vérification SHA-256. Dans Réglages → Agent Windows, la recherche peut être désactivée ou lancée à la demande.
- Nouvelle tentative HID++ ciblée dès que la souris bouge si la G502 n’a pas été découverte au démarrage.
- Retour automatique au mode embarqué si la souris démarre en mode Logitech Host. Le profil actif est relu avant le pilotage RGB.
- Nettoyage vérifié des indicateurs de contrôle LED restés actifs après une session précédente.
- G502 X PLUS avec huit LED pilotées en HID++ pour garder le profil embarqué et le bouton G5. Reprise après veille et réglages communs aux deux méthodes de détection.
- Réglages de la tour simplifiés, diagnostics regroupés, prise en charge du démarrage différé d’OpenRGB.

**Migration depuis la 1.0.x** — applique tes réglages et lance une fois l’installateur Windows x64. Les versions antérieures ne consultent pas GitHub. Le programme d’installation est non signé.

**Accès privé** — installe GitHub CLI pour Windows à son emplacement standard et connecte un compte autorisé avec `gh auth login --hostname github.com`. Le pilote RGB reste utilisable hors ligne.
