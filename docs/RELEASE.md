## PrismRGB 1.5.1 · Windows x64

### English

- PrismRGB handles display power changes separately from Windows lock and sleep events.
- If the agent exits with an error while the desktop window is open, the window tries to restart it with your saved profile and leaves OpenRGB running. Recovery is limited to one attempt every five minutes.
- If the connection drops, the window shows a warning and temporarily disables controls. They become available again when the connection returns.
- A new local log (session.log) records recent events to help diagnose unexpected exits.

The Windows installer is unsigned.

### Français

- PrismRGB gère séparément l’extinction des écrans, le verrouillage de Windows et la mise en veille.
- Si l’agent s’arrête avec une erreur pendant que la fenêtre de bureau est ouverte, celle-ci tente de le relancer avec le profil enregistré, sans redémarrer OpenRGB. Une seule tentative est autorisée par période de cinq minutes.
- En cas de perte de connexion, la fenêtre affiche un avertissement et désactive temporairement les commandes. Elles redeviennent disponibles dès la reconnexion.
- Un nouveau journal local (session.log) conserve les événements récents pour faciliter le diagnostic des arrêts inattendus.

L’installateur Windows n’est pas signé.
