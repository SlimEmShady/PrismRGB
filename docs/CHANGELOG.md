# PrismRGB 2.1.0

- Crée ou duplique un profil dans le Studio. La section « Mes profils » apparaît au-dessus des 15 profils par défaut dès que tu as un profil personnel.
- Clique sur l’étoile pour placer tes favoris en tête de chaque section et de la liste déroulante.
- Ajuste l’effet, la luminosité, la saturation, la vitesse et la direction des profils par défaut. Les réglages sont enregistrés et tu peux rétablir les valeurs d’origine.
- Modifier, ajouter ou retirer une couleur dans un profil par défaut crée une copie personnelle avec tes réglages. La palette d’origine reste disponible.
- Saisis une valeur à côté de chaque curseur. Dans Disposition, la rotation avance par pas de 5° et le champ numérique permet de régler l’angle au degré près.

# PrismRGB 2.0.0

- Moteur d’éclairage réorganisé autour de palettes et positions LED compilées, avec réutilisation des buffers de rendu.
- Transport OpenRGB, pilotage HID++ de la G502 et suivi des entrées Windows isolés pour faciliter la maintenance et limiter les blocages entre périphériques.
- Reconnexion et réveil des périphériques renforcés, avec couverture de tests répétant les cycles de veille et de reconnexion.
- Interface Vue découpée en composants dédiés, avec aperçu masqué mis en pause et synchronisation de l’état améliorée.
- Affichage à la demande du CPU et de la mémoire utilisés par l’agent Windows.

# PrismRGB 1.5.1

- PrismRGB gère séparément l’extinction des écrans, le verrouillage de Windows et la mise en veille.
- Si l’agent s’arrête avec une erreur pendant que la fenêtre de bureau est ouverte, celle-ci tente de le relancer avec le profil enregistré, sans redémarrer OpenRGB. Une seule tentative est autorisée par période de cinq minutes.
- En cas de perte de connexion, la fenêtre affiche un avertissement et désactive temporairement les commandes. Elles redeviennent disponibles dès la reconnexion.
- Un nouveau journal local (session.log) conserve les événements récents pour faciliter le diagnostic des arrêts inattendus.

# PrismRGB 1.5.0

- Réouverture automatique de PrismRGB après une mise à jour depuis l’application.
- Démarrage accéléré facultatif du service OpenRGB après stabilisation USB, avec démarrage différé de Windows en secours.
- Démarrage en deux temps sur les cartes compatibles avec le contrôleur IT5711 pour limiter les clignotements au lancement des effets.
- Affichage des délais de connexion et de premier envoi à la carte mère, avec des messages d’erreur numérotés.
- Correction des lectures du registre lors de l’activation et du premier démarrage.

# PrismRGB 1.4.1

- Ajout du lien vers le dépôt GitHub dans les réglages, à côté de la version de l’agent.
- Instructions de test en local sous Windows et Linux dans le README en anglais et en français.

# PrismRGB 1.4.0

Cette version publique regroupe les changements des versions de test 1.3.1 à 1.3.5.

- Notes de version cumulées avant confirmation de la mise à jour.
- Redétection du G915 au réveil et animation plus régulière.
- Calibration des huit LED de la G502 X PLUS dans la disposition.
- Correction des listes déroulantes et amélioration de la reprise après verrouillage ou veille.

# PrismRGB 1.3.5

- Détection du G915 au réveil après un démarrage sans activité clavier. Vérification préalable de la liste OpenRGB et limitation des recherches globales en présence d’une carte mère.
- Fenêtre des notes de version cumulées avant installation, avec confirmation explicite, gestion des notes manquantes et affichage français ou anglais.

# PrismRGB 1.3.4

- Enregistrement des listes après la prise en compte du choix par Vue.
- Cadence régulière adaptée au G915, avec un plafond de 20 FPS ou 15 FPS en mode Éco.
- Vérification de l’état de verrouillage, restauration des icônes, reprise du serveur local et isolation des requêtes d’état bloquées.

# PrismRGB 1.3.3

- Les claviers suivent la fréquence globale, même en mode Éco. Suppression du sélecteur de cadence du G915.

# PrismRGB 1.3.2

- La G502 X PLUS suit toujours le plan en conservant la calibration de ses huit LED.

# PrismRGB 1.3.1

- G502 X PLUS · propagation au choix, identification et calibration individuelle des huit LED.

# PrismRGB 1.3.0

- Accès direct aux langues dans la barre du haut et dix nouvelles ambiances.
- Correction des valeurs traduites et des conflits entre sauvegarde et test des LED.
- Requêtes locales limitées et mises à jour publiques sans jeton GitHub.
- Séparation du front Vue, de l’agent Go, de la fenêtre Windows et de la documentation.

# PrismRGB 1.2.3

- Fixed the language initialization error that caused a blank interface at launch.
- The desktop window waits for the local UI server before opening.

# PrismRGB 1.2.2

- Added startup checks to prevent the desktop window opening before its local UI server.

# PrismRGB 1.2.1

- Interface en anglais et en français, avec sélection automatique de la langue au premier lancement.
- Les réglages RGB sont enregistrés automatiquement après chaque modification.
- README simplifié en anglais et en français.

# PrismRGB 1.1.4

- Version de diffusion du correctif HID++ validé sur la G502 X PLUS : PrismRGB libère et vérifie
  les anciens indicateurs de contrôle LED avant de reprendre le pilotage, sans débrancher le récepteur.

# PrismRGB 1.1.3

- Libère et vérifie l’ancien contrôle HID++ des LED après une fermeture interrompue, puis reprend le pilotage G502 avec son masque d’événements dédié.
- Le message de conflit précise si OpenRGB ou un autre logiciel conserve encore le contrôle.

# PrismRGB 1.1.2

- Si la G502 X PLUS est en mode Host, PrismRGB demande le retour au mode embarqué avant de piloter les huit LED, puis relit et vérifie le profil actif.
- Aucun profil, bouton ni réglage enregistré n’est réécrit. Un changement de mode pendant une session déclenche une restitution puis une reprise contrôlée.

# PrismRGB 1.1.1

- Réveille automatiquement la recherche HID++ de la G502 après un mouvement de souris si elle manque de l’inventaire OpenRGB.
- Limite les demandes à une par tranche de 20 secondes et n’effectue aucune redétection globale d’OpenRGB.

## PrismRGB 1.1.0 pour Windows x64

- Recherche des versions stables au démarrage, confirmation avant installation et vérification SHA-256. Dans Réglages → Agent Windows, la recherche peut être désactivée ou lancée à la demande.
- G502 X PLUS avec huit LED pilotées en HID++ pour garder le profil embarqué et le bouton G5. Reprise après veille et réglages communs aux deux méthodes de détection.
- Réglages de la tour simplifiés, diagnostics regroupés, prise en charge du démarrage différé d’OpenRGB.

**Migration depuis la 1.0.x** — applique tes réglages et lance une fois l’installateur Windows x64. Les versions antérieures ne consultent pas GitHub. Le programme d’installation est non signé.

**Accès privé** — installe GitHub CLI pour Windows à son emplacement standard et connecte un compte autorisé avec `gh auth login --hostname github.com`. Le pilote RGB reste utilisable hors ligne.
# PrismRGB 1.0.5

- Réglages communs pour une G502 X PLUS unique détectée par OpenRGB ou HID++. Reprise du contrôle des LED après veille avec vérification du profil, sans écriture de profil.
- Si une source individuelle change, le groupe Souris peut réveiller la G502. L’option stricte conserve le fonctionnement individuel.
- Réglage unique pour l’effet de la tour. Maintenance OpenRGB et diagnostics repliés. Le démarrage Windows existant est conservé.
- Validation physique à effectuer avec OpenRGB actif, y compris G5, la veille et le retour du récepteur.

# PrismRGB 1.0.4 — démarrage et détection de la souris

- Si une G502 X PLUS manque dans OpenRGB, recherche HID++ en lecture seule après connexion au SDK. L’ajout local ne change aucun indice OpenRGB et ne redémarre pas les effets des autres appareils.
- Suppression des recherches globales automatiques pour une souris absente ou si une carte mère est présente. Le bouton de redétection globale reste disponible manuellement.
- Proposition de retour au démarrage différé si le démarrage à 10 secondes est géré par PrismRGB. Le réglage nécessite une confirmation et concerne tous les utilisateurs. La disparition des flashs après redémarrage reste à vérifier sur la Z890.

# PrismRGB 1.0.3 — validation Windows

- G502 X PLUS avec huit LED — pilotage HID++ séparé du SDK, vérification du profil embarqué, affichage de l’état et restitution à la fermeture. Le prototype isolé a conservé G5 en couleur fixe et en animation. La coexistence avec le service OpenRGB reste à valider sur matériel.
- Relecture de l’inventaire lors des changements de périphériques Windows, détection des changements de matrice et réarmement de la recherche après retour des appareils.
- Sélection explicite de modes par LED supplémentaires sur les contrôleurs compatibles. Reconnaissance des claviers auxiliaires et de certains refroidissements liquides.
- Découpage du moteur, du transport HID et de quatre panneaux Vue. Le cache de rendu regroupe les données par contrôleur.
- Tests de routage clavier et souris, robustesse des descriptions SDK, concurrence et persistance du réglage d’animation.

# PrismRGB 1.0.2 — essai G502 X PLUS

- Si Direct est déjà actif et Static ne gère qu’une couleur, PrismRGB envoie uniquement les couleurs des LED sans commande de changement de mode.
- Dégradé figé par défaut sur ce chemin, avec animation optionnelle dans Disposition. Les réglages de veille et de luminosité restent actifs.
- Si ce mode Direct est inactif, le pilotage reste suspendu. Les contrôleurs avec Static par LED conservent leur chemin existant.

# PrismRGB 1.0.1 — essai G502 X PLUS

- Utilisation du mode Static par LED pour la G502 X PLUS avec animation calculée par PrismRGB. Aucun passage automatique en Direct pour ce modèle.
- Pilotage indisponible si le serveur ne propose pas de mode Static par LED sans sauvegarde automatique. Les réglages de batterie restent indépendants.

# PrismRGB 1.0.0

- Installation Windows par utilisateur avec raccourcis, migration des réglages et désinstallation.
- Interface WebView2 séparée de l’agent léger. Les effets continuent lorsque la fenêtre se ferme.
- Détection du service OpenRGB, installation si nécessaire et mise à jour à la demande via WinGet.
- Lancement rapide du service après connexion, retour possible au démarrage automatique différé.
- Suppression du délai global de 20 secondes et de la réinitialisation automatique de la Z890.
- Conservation du Studio, du plan animé, des profils, des fonctions d’économie d’énergie, des jauges et du rapport anonyme.
