# PrismRGB 1.1.0

Gestion locale des éclairages RGB sous Windows 11 x64. L’agent Go utilise le SDK OpenRGB pour recenser les périphériques et piloter leurs couleurs. Pour la G502 X PLUS, il communique directement avec les huit LED via HID++ afin de conserver le profil embarqué. Voir le [guide](GUIDE.md) pour les limites et la vérification de G5. La fenêtre Vue 3 et TypeScript utilise Microsoft Edge WebView2 et se ferme indépendamment de l’agent. En cas d’indisponibilité du moteur WebView2, le navigateur peut ouvrir l’interface locale.

## Installation

1. Si tu utilises déjà PrismRGB, clique sur **Appliquer** et laisse l’ancien agent ouvert. Conserve une copie de ton fichier de configuration.
2. Lance **PrismRGB-Setup-1.1.0-x64.exe**. L’assistant installe l’application dans le dossier Programs de ton profil Windows. Il crée des raccourcis sur le Bureau et dans le menu Démarrer.
3. En l’absence d’OpenRGB, l’assistant utilise WinGet pour le paquet OpenRGB.OpenRGB et ses dépendances, dont Visual C++ et PawnIO. Internet et une autorisation Windows peuvent être nécessaires. Si WinGet est indisponible, actualise App Installer puis réessaie dans Réglages.
4. Si le lancement rapide à 10 secondes est actif, l’assistant propose le démarrage différé pour le prochain démarrage Windows. Choisis Oui et accepte la demande Windows si ta tour clignote. Le délai peut atteindre plusieurs minutes. L’application attend automatiquement le serveur sur 127.0.0.1, port 6742.
5. Ouvre le Studio, active les périphériques voulus, choisis un profil et applique. Fermer la fenêtre laisse l’agent près de l’horloge. Le raccourci Ctrl + Alt + L active ou coupe les éclairages pilotés.

Le serveur de configuration écoute sur 127.0.0.1, port 17841. Ne publie pas ces ports sur le réseau. Les profils, le plan et les réglages restent locaux.

## Migration et maintenance

Au premier passage, l’installateur recherche l’agent PrismRGB actif ou son entrée de démarrage. Il copie les réglages enregistrés si la destination est vide. Il ne supprime pas l’ancien dossier et ne copie pas son exécutable OpenRGB. Si aucune installation précédente n’est identifiable, quitte l’agent et copie ton config.json dans %LOCALAPPDATA%\Programs\PrismRGB avant de le relancer.

Dans **Réglages → OpenRGB → Connexion et mises à jour**, tu peux actualiser la détection et lancer une mise à jour WinGet. Celle-ci demande confirmation et peut interrompre temporairement l’éclairage. Les installations portables et les installations personnalisées sans entrée de registre ne sont pas toutes identifiables. Utilise le prochain installateur pour mettre à jour PrismRGB.

Les anciennes versions proposaient un mode rapide qui crée une tâche Windows nommée PrismRGB-OpenRGB-Logon. Elle lance uniquement sc.exe start OpenRGB sous le compte système, à chaque ouverture de session, avec un délai de dix secondes. Le service passe en manuel après vérification de la tâche. Aucune commande de redémarrage forcé, aucun programme utilisateur dans la tâche. Le délai vise la demande de lancement, pas la fin de la détection USB.

L’option **Démarrage différé** restaure le démarrage automatique différé et supprime la tâche gérée. En cas de flashs, désactive le pilotage de la carte dans Disposition avant de régler la couleur dans OpenRGB.

La désinstallation depuis les Applications Windows conserve les réglages et OpenRGB. Elle demande l’autorisation de restaurer le mode de démarrage antérieur si la tâche rapide gérée est présente. Ces réglages de service sont communs au PC.

Voir le [guide](GUIDE.md) pour les effets, les profils par application, les zones ARGB, les touches G et la gestion des batteries.

## Développement

- Windows x64, Go 1.24.6 ou supérieur, Node.js 24 avec npm et NSIS 3 Unicode.
- Exécuter build.cmd dans le dossier du dépôt. Le résultat est dans out.
- Sous Linux, exécuter npm ci puis npm run build et go test ./... pour les tests simulés. Le binaire Go Linux active uniquement la simulation. Les tests de politique Windows utilisent des doublures via pwsh -File installer/check-policy.ps1.
- Le workflow GitHub compile l’installateur et le fournit comme artefact privé si les Actions sont activées. Il ne change jamais la visibilité du dépôt.

## Validation Windows avant diffusion

- Vérifier l’installation avec puis sans service OpenRGB préexistant, la demande UAC, son refus, la mise à jour WinGet et la désinstallation.
- Contrôler à la connexion que la tâche lance le service une seule fois. Vérifier les LED après redémarrage et la reprise de veille, les niveaux de batterie et la disposition.
- Vérifier le retour au démarrage différé, le lancement manuel et l’absence de seconde instance.
- L’installateur n’est pas signé. Les essais simulés ne confirment pas le comportement physique des périphériques.

OpenRGB est un projet indépendant distribué séparément. Voir [OpenRGB](https://openrgb.org/releases) et [les notices](NOTICES.txt).

## Mises à jour de PrismRGB

La recherche commence environ douze secondes après le lancement de l’agent, y compris à l’ouverture de session. Elle consulte la dernière release stable de SlimEmShady/PrismRGB. En cas d’indisponibilité, consulte Réglages → Agent Windows puis clique sur Vérifier maintenant. Une case permet de désactiver la recherche automatique. Applique tes réglages avant d’accepter une mise à jour.

Pour le dépôt privé, installe GitHub CLI dans le dossier standard GitHub CLI de Program Files ou LocalAppData/Programs, puis lance `gh auth login --hostname github.com` avec un compte qui peut lire les releases. PrismRGB utilise le jeton de cette session en mémoire pour l’API GitHub. Les redirections vers les fichiers GitHub n’emportent aucun jeton. L’application ne transmet aucun profil ni inventaire matériel.

Une version plus récente doit fournir le fichier Windows x64 attendu et son empreinte SHA-256 sur GitHub. L’agent vérifie le nom, la taille et l’empreinte avant de lancer NSIS avec /S. Cette vérification ne remplace pas une signature de code. Le programme d’installation ferme l’agent et le relance après installation. Seules les mises à jour de PrismRGB utilisent ce mécanisme.

Pour publier une version stable, synchronise les numéros de version, actualise RELEASE.md et le nom du fichier du workflow, puis pousse sur main un commit dont le titre est exactement Release vX.Y.Z. La publication dépend de la réussite des tests et de la compilation Windows.
