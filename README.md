# PrismRGB 1.0.0

Gestion locale des éclairages RGB sous Windows 11 x64. L’agent Go pilote les périphériques via le serveur SDK OpenRGB. La fenêtre Vue 3 et TypeScript utilise Microsoft Edge WebView2 et se ferme indépendamment de l’agent. En cas d’indisponibilité du moteur WebView2, le navigateur peut ouvrir l’interface locale.

## Installation

1. Si tu utilises déjà PrismRGB, clique sur **Appliquer** et laisse l’ancien agent ouvert. Conserve une copie de ton fichier de configuration.
2. Lance **PrismRGB-Setup-1.0.0-x64.exe**. L’assistant installe l’application dans le dossier Programs de ton profil Windows. Il crée des raccourcis sur le Bureau et dans le menu Démarrer.
3. En l’absence d’OpenRGB, l’assistant utilise WinGet pour le paquet OpenRGB.OpenRGB et ses dépendances, dont Visual C++ et PawnIO. Internet et une autorisation Windows peuvent être nécessaires. Si WinGet est indisponible, actualise App Installer puis réessaie dans Réglages.
4. Si le service OpenRGB est installé, choisis si tu veux le lancer dix secondes après la connexion Windows. Tu peux conserver le démarrage existant. L’application attend automatiquement le serveur sur 127.0.0.1, port 6742.
5. Ouvre le Studio, active les périphériques voulus, choisis un profil et applique. Fermer la fenêtre laisse l’agent près de l’horloge. Le raccourci Ctrl + Alt + L active ou coupe les éclairages pilotés.

Le serveur de configuration écoute sur 127.0.0.1, port 17841. Ne publie pas ces ports sur le réseau. Les profils, le plan et les réglages restent locaux.

## Migration et maintenance

Au premier passage, l’installateur recherche l’agent PrismRGB actif ou son entrée de démarrage. Il copie les réglages enregistrés si la destination est vide. Il ne supprime pas l’ancien dossier et ne copie pas son exécutable OpenRGB. Si aucune installation précédente n’est identifiable, quitte l’agent et copie ton config.json dans %LOCALAPPDATA%\Programs\PrismRGB avant de le relancer.

Dans **Réglages → Connexion OpenRGB**, tu peux actualiser la détection et lancer une mise à jour WinGet. Celle-ci demande confirmation et peut interrompre temporairement l’éclairage. Les installations portables et les installations personnalisées sans entrée de registre ne sont pas toutes identifiables. Utilise le prochain installateur pour mettre à jour PrismRGB.

L’option rapide crée une tâche Windows nommée PrismRGB-OpenRGB-Logon. Elle lance uniquement sc.exe start OpenRGB sous le compte système, à chaque ouverture de session, avec un délai de dix secondes. Le service passe en manuel après vérification de la tâche. Aucune commande de redémarrage forcé, aucun programme utilisateur dans la tâche. Le délai vise la demande de lancement, pas la fin de la détection USB.

L’option **Démarrage différé** restaure le démarrage automatique différé et supprime la tâche gérée. Ce réglage a stabilisé l’éclairage sur la configuration Z890 de référence. Le délai de dix secondes reste à valider sur matériel. Le mode Direct ne se réinitialise plus automatiquement. En cas de flashs, utilise **Laisser la carte à OpenRGB** puis applique une couleur stable dans OpenRGB.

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
