## Logitech G502 X PLUS et bouton G5

PrismRGB attend la connexion au SDK OpenRGB. Si la G502 X PLUS ne figure pas dans son inventaire, PrismRGB interroge directement les récepteurs Logitech après stabilisation USB, avec trois tentatives espacées de 20 secondes en cas d’échec. Dans **Réglages → Diagnostic des périphériques → Souris Logitech**, le bouton **Rechercher la G502 via HID++** permet de relancer uniquement cette recherche. Réveille la souris avant de cliquer. Pour une G502 X PLUS unique, les deux détections partagent les réglages après application. Si deux réglages existaient, la détection directe est prioritaire. Vérifie le pilotage une première fois.

 Ferme G HUB et évite les effets ou profils OpenRGB automatiques sur la souris. Si G5 a déjà cessé de fonctionner, désactive son pilotage RGB dans PrismRGB, applique les réglages et rebranche le récepteur LIGHTSPEED.

1. Dans **Disposition**, sélectionne **G502 X PLUS**. Vérifie que le panneau indique **HID++ · 8 LED**.
2. Coche **Pilotage RGB** et **Activer l’animation de la souris**. Choisis une vague dans le Studio. Sans animation, la souris conserve un dégradé fixe.
3. Vérifie que le statut indique **HID++ actif** avec le numéro de ton profil embarqué. Vérifie G4 et G5 dans le navigateur, puis après un réveil de la souris et une reconnexion du récepteur.
4. Si l’éclairage est occupé, ferme les autres logiciels qui pilotent la souris. Un nouvel essai a lieu après 15 secondes en cas d’erreur. En cas de perte de G5, désactive le pilotage de la souris, applique et rebranche le récepteur.

PrismRGB lit le mode et le profil, sans réaffecter les touches ni écrire de profil. Il demande la restitution des LED à la désactivation ou à la fermeture normale. Un autre logiciel peut toujours changer le mode de la souris. Le pilote suspend le pilotage si le mode logiciel est détecté. Le pilote est prévu pour une seule G502 X PLUS avec huit LED et les fonctions HID++ correspondantes. Il ne revient jamais au pilotage RGB OpenRGB pour ce modèle reconnu.

La souris reçoit au maximum dix images par seconde. Les trames identiques sont ignorées. La mesure de batterie peut momentanément interrompre les envois.

## Compatibilité

- **Direct** permet les animations synchronisées sur les LED adressables. Une seule LED logique produit une seule couleur à la fois.
- **Couleur fixe** utilise une couleur échantillonnée au centre de la forme au début du cycle. Les modes statiques reconnus doivent accepter une palette d’une couleur. Le réglage est envoyé via UpdateMode sans appel à SaveMode. Les modes signalant une sauvegarde automatique sont exclus.
- **Aucune LED** peut correspondre à une zone à dimensionner. Vérifie sa documentation.
- **Lecture seule** indique que le moteur ne reconnaît aucun mode sûr pour piloter les couleurs de ce contrôleur.

Ces indications reposent sur les capacités annoncées par OpenRGB. Après une reprise de veille ou un changement matériel signalé par Windows, PrismRGB relit le SDK. Si la liste reste incomplète, essaie **Réglages → Diagnostic des périphériques → Redétecter les périphériques**.

## Transférer ses réglages

Partage uniquement l’installateur. Garde ton propre config.json et les sauvegardes .bak sur ton PC.

- **Studio → Exporter** enregistre le profil courant sans l’application associée. Vérifie le nom que tu as donné au profil. Importer crée un nouveau profil.
- **Disposition → Exporter le plan** enregistre les types, les formes, les positions, les dimensions, l’orientation et l’inversion des LED. Lors de l’import, vérifie les associations proposées, notamment en présence de plusieurs périphériques du même type. Clique sur **Prévisualiser le plan**. Les associations de batterie, les touches personnalisées et le nombre de LED restent locaux.
- **Réglages → Diagnostic des périphériques → Rapport anonyme** crée un JSON local avec la version, les types, les modes disponibles en nombre, les tailles des zones et la capacité de pilotage. Il exclut les noms, numéros de série, identifiants USB, chemins, profils et données de saisie. Tu peux préciser la marque et le modèle séparément pour faciliter un diagnostic. Aucun envoi automatique.

## Autonomie

Dans **Énergie**, le mode Éco est disponible pour chaque appareil pilotable. Il est indépendant du choix « Appareil sans fil ». Ce choix permet d’associer manuellement une jauge Windows. Sans source explicite, un casque ou un autre appareil utilise l’activité combinée du clavier et de la souris. L’écoute audio seule ne réveille pas les LED.

La lecture Windows est facultative et initialement désactivée. Active-la et applique les réglages. L’agent consulte les propriétés de batterie disponibles toutes les cinq minutes hors verrouillage. Une valeur peut être mise en cache par Windows et ne renseigne pas l’état de charge. La zone de notification accepte jusqu’à huit jauges Windows en plus des deux jauges Logitech. Si un même appareil est exposé par les deux sources, deux jauges peuvent apparaître. Les autres protocoles propriétaires ne sont pas inclus.


## Détection du G915

Dans Réglages, Diagnostic G915 indique séparément la présence dans OpenRGB, l’activité de tous les claviers Windows et la batterie. Une frappe Windows ne suffit pas à identifier le modèle du clavier.

Si le G915 est absent, réveille-le et clique sur Redétecter les périphériques. La recherche interrompt temporairement les effets et nécessite le SDK 5 ou ultérieur. Le bouton circulaire de Studio reste une simple relecture de la liste. Une nouvelle recherche est possible après 15 s.

Les lectures de batterie attendent la connexion OpenRGB puis 5 secondes de stabilisation. La recherche attend que le relevé en cours se termine. Si le G915 manque encore, désactive Lire les batteries Logitech dans Énergie, applique, puis relance la détection. Le premier relevé automatique de chaque appareil détecté ne nécessite plus de frappe ni de mouvement. Si la batterie est inconnue, deux tentatives ciblées suivent après 15 puis 45 secondes, avec une vérification toutes les cinq secondes. Après ces essais, les échecs sont retentés après une minute en activité.

Si le G915 précédemment configuré et activé manque au démarrage, appuie sur une touche. PrismRGB vérifie la liste OpenRGB et lance une détection si nécessaire, même si la souris est aussi absente. Avec une carte mère, PrismRGB attend une frappe provenant d’un clavier Logitech identifié par Windows ou de la source associée au G915. Le mouvement d’une souris ne suffit pas.

La recherche attend au moins 20 secondes après le démarrage, la stabilisation USB, le déverrouillage et la fin d’un relevé de batterie. Si OpenRGB doit redétecter les appareils (SDK 5 ou plus récent), tous les effets peuvent se suspendre quelques secondes. Une frappe continue ne provoque pas de recherches en boucle. Après une tentative infructueuse, une nouvelle frappe après une minute de silence permet un nouvel essai. La détection manuelle reste disponible dans Réglages.


## Diagnostic des batteries

Dans Énergie, « Dernière tentative » compte les niveaux de charge obtenus. Si le compteur reste à zéro, ouvre Diagnostic USB puis clique sur « Copier le diagnostic ». Le relevé s’exécute dans un processus local séparé, limité à 12 secondes. Le journal aide à distinguer un problème d’ouverture USB, une absence de réponse HID++ ou une charge indisponible sur un appareil reconnu.

## Icônes et batterie

Le logo PrismRGB est intégré dans le favicon Chrome, le fichier Windows et la zone de notification. Un clic gauche sur une icône ouvre le tableau de bord. Le clic droit ouvre le menu. Si Windows masque les icônes, déplace-les depuis le chevron vers la zone près de l’horloge.

Les icônes numériques LIGHTSPEED apparaissent selon les modèles détectés. La barre violette indique le clavier et la barre cyan la souris. Le fond passe au vert pendant la charge signalée et au rouge à 20 % ou moins hors charge. Survole une icône pour lire l’heure du dernier relevé. Un tiret indique l’absence de mesure récente.

Dans Énergie, « Lire les batteries Logitech » et « Afficher les niveaux près de l’horloge » se règlent séparément. Attends la détection et la stabilisation USB. Après une mesure réussie, la lecture automatique a lieu au maximum toutes les cinq minutes par catégorie et seulement si une activité récente est détectée. Aucun relevé automatique pendant le verrouillage. « Relever maintenant » lance une demande ponctuelle, limitée à une toutes les 15 secondes. Les mesures expirent après 15 minutes et restent en mémoire uniquement.

La lecture utilise les interfaces HID++ accessibles sous Windows, les noms G915 et G502 X, les fonctions de batterie 0x1004 puis 0x1000. Aucune commande de modification des profils Logitech n’est envoyée par ce module. Le résultat dépend du récepteur, de son firmware et de l’accès simultané avec OpenRGB. Bluetooth et les récepteurs à plusieurs appareils identiques ne sont pas validés. Si un tiret persiste, réveille les deux appareils en LIGHTSPEED et lance un relevé manuel. Si les saccades réapparaissent au moment des relevés, désactive uniquement la lecture Logitech et applique.

## Économie d’énergie

Le mode Éco est activé par défaut pour les modèles G915 et G502 X reconnus, même en USB. Il peut être désactivé séparément pour chaque appareil. Il applique 55 % de la luminosité déjà réglée, ou 25 % à 20 % de batterie ou moins hors charge. Il plafonne la souris à 10 FPS et le G915 à 15 FPS. Les autres appareils conservent leurs paramètres.

Sans source explicite, le clavier et la souris utilisent chacun leur propre type d’activité. Les délais personnalisés restent prioritaires. Si le délai d’extinction est nul, le mode Éco applique 60 secondes. Après extinction, les trames identiques ne sont plus renvoyées. La commande de noir n’impose pas la mise en veille radio du périphérique. Pour obtenir « Jamais de veille », désactive le mode Éco et choisis cette option.

Les gains d’autonomie en heures ne sont pas mesurés. Pour comparer, relève les pourcentages au début et à la fin de deux sessions d’usage comparable, avec la même animation et le mode Éco activé puis désactivé.

## Correctif du G915 X LS

Pause/Break reste dans la matrice Keyboard. Lecture/Pause et G8 restent distinctes dans Extras. La migration des anciennes positions est automatique. Les associations de Lecture et G8 touchées par le décalage sont rétablies à partir des informations du SDK. Les autres corrections compatibles sont conservées. La prochaine sauvegarde automatique enregistrera la migration dans config.json.

## Réglages du G915 X LS

Le G915 utilise la fréquence maximale définie dans Réglages dans la limite de 20 FPS, ou 15 FPS en mode Éco. Les autres claviers suivent la fréquence globale. Le lissage de la vague reste disponible dans Disposition pour le G915. Compare également avec une couleur fixe claire et la veille désactivée. Si les flashs existent aussi en fixe, isole le problème en comparant USB et LIGHTSPEED et en vérifiant que G HUB ne contrôle pas simultanément l’éclairage.

Dans le plan, G1 à G5 sont placées à gauche, G6 à G9 en haut, et le logo dans le coin supérieur gauche. La version lit la matrice principale et les noms et codes des LED OpenRGB. Les positions des touches supplémentaires restent des approximations. Quand les données manquent, l’ordre est estimé. La forme Clavier doit être sélectionnée. Si OpenRGB ne déclare pas les LED supplémentaires, PrismRGB ne peut pas les créer.

Dans Logo et touches G, clique sur une position, puis sur Identifier la LED. Pendant huit secondes, seule la LED ciblée du clavier devient cyan. Les autres périphériques continuent leur animation. Si la touche allumée diffère de la touche sélectionnée, choisis son vrai nom dans Touche physique. Les deux positions sont échangées. Applique et vérifie. Réinitialiser efface les corrections de ce clavier. Les associations suivent l’ordre des LED exposées par le SDK. Vérifie-les si une mise à jour OpenRGB réordonne les LED.

## Diagnostic G915 X LS

Dans Énergie, sélectionne le clavier et la source Clavier. Tape du texte dans le Bloc-notes en gardant le compteur visible. Le compteur doit revenir à zéro à la frappe et continuer de monter quand tu bouges uniquement la souris. Si tu utilises un identifiant individuel, la version 0.3 accepte également les autres interfaces clavier par défaut. Coche « Limiter au seul identifiant choisi » si tu as plusieurs claviers. En mode Éco, le décompte commence au démarrage si aucune entrée n’a été détectée.

Si le compteur revient à zéro mais que le violet semble presque éteint, essaie un plancher de 30 %. Il relève les couleurs sombres avant application de la luminosité et des délais. Pour distinguer la gestion d’énergie interne du clavier, désactive le mode Éco et teste ensuite une couleur fixe claire avec « Jamais de veille ». Compare enfin 10 et 20 FPS en choisissant 10 puis 24 FPS dans les réglages globaux, mode Éco désactivé. Un débit trop élevé peut saturer le contrôleur. Les FPS sont un plafond et non une mesure.

## Disposition et Z890

### Accélérer le service OpenRGB

Si les LED restent éteintes plusieurs minutes après la connexion à Windows, ouvre **Réglages → OpenRGB → Connexion et mises à jour**. Vérifie que le service est en démarrage automatique différé. Note le temps entre le lancement de PrismRGB et la première connexion au SDK. Clique sur **Activer le démarrage en deux temps** pour une Z890 AORUS avec contrôleur IT5711, ou **Activer le démarrage accéléré** sur les autres configurations. Si tu avais déjà activé le mode accéléré, sélectionne explicitement le nouveau mode. Accepte la demande Windows et vérifie que **Service Windows** indique le mode choisi avant de redémarrer le PC. Si la modification échoue, note le message et son numéro. Le code 41 signale une annulation, 50 un échec d’enregistrement de la tâche, 51 un échec de vérification et 52 un échec de confirmation dans le registre. Le mode en deux temps vérifie la présence de l’IT5711 à l’ouverture de session même s’il était absent au clic. Le réglage s’applique à tous les utilisateurs.

Une tâche Windows attend 20 secondes après l’ouverture de session puis compare trois inventaires USB et HID espacés de cinq secondes. Si le contrôleur IT5711 était présent lors de l’activation, sa présence est requise. La tâche peut demander le démarrage du service au plus tôt après 30 secondes. Si les périphériques changent ou signalent une erreur, elle attend, dans la limite de neuf relevés. Windows conserve son démarrage différé. Si OpenRGB est déjà ouvert, la tâche le laisse fonctionner.

En **deux temps**, la tâche attend que le service qu’elle vient de lancer écoute sur le port 6742, attend cinq secondes, vérifie à nouveau son identité et le redémarre une seule fois par démarrage Windows. Les autres clients OpenRGB peuvent être brièvement déconnectés. PrismRGB attend le nouveau processus et un inventaire stable avant d’appliquer les effets. Si le redémarrage ne peut pas être confirmé après la prise en charge du service, PrismRGB suspend les envois à la carte mère pour cette connexion. Les autres appareils restent utilisables si le serveur répond.

Compare les temps de connexion après redémarrage. Un inventaire stable ne garantit pas que le micrologiciel de la carte est prêt. Si la tour clignote, choisis **Passer au démarrage différé** au même endroit puis redémarre Windows.

### Éclairage de la tour

Dans **Réglages → Éclairage de la tour**, choisis le profil synchronisé, le dégradé immobile ou la première couleur du profil si disponible. Active ou désactive le pilotage dans Disposition. Les options de maintenance sont regroupées dans **OpenRGB → Connexion et mises à jour**.

Le plan affiche le profil sélectionné. Les silhouettes sont des approximations et ne reproduisent pas chaque touche ni l’emplacement exact des LED. Les trois cercles du dessin de carte mère représentent les trois en-têtes, pas un inventaire de tes ventilateurs. La couleur d’un point dépend de sa position, de la taille et de la rotation. Le fond ne simule pas la veille ni l’atténuation individuelle. La forme Ventilateur distribue les points d’un contrôleur en cercle. Les zones ne se déplacent pas séparément.

1. Active la carte mère dans Studio. Dans Disposition, sélectionne la Z890 et teste ARGB_V2_1. Le test met les autres zones de cette carte au noir et alterne rouge, vert et bleu à intensité réduite pendant huit secondes. Pour arrêter plus tôt, utilise Arrêter le test. La commande est immédiate.
2. Si seule la première LED change, vérifie le nombre de LED adressables de chaque élément avant de cliquer sur Ajuster. La taille est envoyée immédiatement à OpenRGB. La valeur affichée ensuite provient de la relecture du SDK. Utilise LED n° pour repérer les points d’une zone déjà dimensionnée.
3. En parallèle, un répartiteur répète le signal. Pour trois ventilateurs identiques de 12 LED en parallèle, configure 12. En série réelle, le même exemple donne 36. Ces chiffres sont des exemples. Voir https://openrgb.org/resize.html. Ne modifie pas les sorties non utilisées. Si la réponse est nulle, compare les autres sorties, puis teste une couleur fixe directement dans OpenRGB après avoir quitté PrismRGB.
4. Si le test fonctionne mais pas la vague, vérifie que le profil actif est Vague, vitesse supérieure à zéro, et que la source de veille de la carte est « Jamais de veille ». Un profil de jeu prioritaire peut remplacer le profil sélectionné.

## Effets et profils

**Mes profils** apparaît au-dessus des profils par défaut dès que tu crées, dupliques ou importes un profil personnel. Clique sur l’étoile d’une vignette pour la mettre en tête de sa section, y compris dans la liste déroulante. Clique à nouveau pour retirer le favori. Le profil actif reste sélectionné.

Tu peux régler l’effet, la vitesse, la luminosité, la saturation et la direction de chaque profil par défaut. **Réinitialiser** rétablit ces réglages sans toucher au favori ni au jeu associé. Modifier, ajouter ou retirer une couleur crée automatiquement une copie dans **Mes profils** avec les réglages en cours. Les changements suivants modifient cette copie. L’original conserve sa palette et son association au jeu. Clique sur une ambiance pour la sélectionner sans modifier ton profil personnel. **Dupliquer** crée une copie modifiable avec un nom disponible, sans association automatique à un jeu. **Créer un profil** ajoute un profil personnel blanc fixe. Les deux actions sélectionnent le nouveau profil. Tu peux conserver jusqu’à 64 profils personnels en plus des modèles. Personnalise la palette, l'angle, la saturation et la luminosité. Pour un arc-en-ciel, sélectionne Spectre. L'illustration et la bande colorée sont des aperçus stylisés. Le moteur projette le dégradé sur les LED selon le plan, avec matrice si disponible. La position, la largeur, la hauteur et la rotation sont communes au contrôleur. Chaque curseur dispose d’un champ numérique synchronisé. La rotation avance par pas de 5°, mais tu peux saisir un angle précis entre 0 et 360°.

Pour changer de profil en jeu, duplique le profil, renseigne le nom exact du processus avec son extension .exe, puis resélectionne ton profil habituel avant d'appliquer. Le premier profil correspondant à la fenêtre au premier plan est prioritaire. L'import JSON ajoute un profil visuel sans association de jeu. Le fichier config.json dans le dossier conserve tous les profils et les associations.


## Reprise après verrouillage

PrismRGB vérifie aussi l’état de la session sur une minuterie. Si l’option d’extinction au verrouillage est activée, l’éclairage reste éteint jusqu’au déverrouillage. Les délais de veille de chaque périphérique continuent de s’appliquer.

L’extinction des écrans seule laisse le moteur actif. Si le processus s’arrête avec un code d’erreur et que la fenêtre de bureau est ouverte, elle tente de relancer le moteur une fois. Un second échec dans les cinq minutes demande une relance manuelle. Quitter et installer une mise à jour restent prioritaires. Si la connexion ne revient pas, ferme la fenêtre et rouvre PrismRGB depuis le menu Démarrer.

Le fichier local `%LOCALAPPDATA%\Programs\PrismRGB\session.log` conserve les événements récents (changement d’état des écrans, veille, reprise et motif de fermeture ou code de sortie observé par la fenêtre). Il ne contient ni frappes ni identifiants USB. Il est réinitialisé à 64 Kio.

Si la fenêtre reste bloquée, ouvre http://127.0.0.1:17841/ dans ton navigateur pour distinguer un problème de fenêtre d’une indisponibilité de l’agent. En cas d’erreur fatale du moteur Go, une trace technique peut être enregistrée dans `%LOCALAPPDATA%\Programs\PrismRGB\crash.log`. Un fichier vide est normal en l’absence de trace. Ce fichier reste local et peut contenir des chemins privés.

## Installer une mise à jour

Dans Réglages, utilise **Vérifier maintenant** ou active la recherche au démarrage. Quand une version est disponible, choisis **Installer la mise à jour**. La fenêtre indique la version installée, la version proposée et les notes des versions stables publiées sur GitHub entre les deux, de la plus récente à la plus ancienne. Une version locale jamais publiée n’a pas de notes sur GitHub.

**Annuler** ou Échap ferme la fenêtre sans téléchargement de l’installateur. **Confirmer l’installation** lance le téléchargement de la version examinée. L’agent vérifie sa taille et son empreinte avant de l’exécuter. L’éclairage peut s’interrompre pendant l’installation.

Si GitHub ne renvoie pas tout l’historique, la fenêtre le signale et permet de réessayer. Les notes anciennes sans sections de langue distinctes restent dans leur format d’origine.
