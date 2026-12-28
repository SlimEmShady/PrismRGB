package agent

import (
	"fmt"
	"time"
)

func probeDevices(req sampleRequest) sampleReport {
	until := time.Now().Add(10 * time.Second)
	if req.Hints == nil {
		req.Hints = map[string]hint{}
	}
	out := sampleReport{Results: map[string]Battery{}, Hints: req.Hints}
	stage("Recherche des interfaces Logitech")
	groups := collections()
	stage("%d groupe(s) USB compatibles", len(groups))
	if len(groups) == 0 {
		out.Error = "Aucune interface HID++ Logitech compatible trouvée."
		return out
	}
	ports, writes, replies := 0, 0, 0
	for key, paths := range groups {
		if time.Now().After(until) || len(out.Results) == len(req.Want) {
			break
		}
		stage("Ouverture du récepteur · %d canal(aux)", len(paths))
		r := openReceiver(paths, until)
		ports += len(r.ports)
		slots := []byte{1, 2, 255}
		for k, h := range req.Hints {
			if h.Group == key && req.Want[k] {
				slots = append([]byte{h.Slot}, slots...)
			}
		}
		seen := map[byte]bool{}
		for _, slot := range slots {
			if seen[slot] || len(r.ports) == 0 || time.Now().After(until) || len(out.Results) == len(req.Want) {
				continue
			}
			seen[slot] = true
			skip := false
			for kind, h := range req.Hints {
				if h.Group == key && h.Slot == slot && !req.Want[kind] {
					skip = true
				}
			}
			if skip {
				continue
			}
			stage("Identification · emplacement %d", slot)
			name := ""
			for _, cached := range req.Hints {
				if cached.Group == key && cached.Slot == slot {
					name = cached.Name
				}
			}
			if name == "" {
				name = featureName(r.request, slot)
			}
			kind := model(name)
			if kind == "" {
				if name != "" {
					stage("Modèle non pris en charge")
				}
				continue
			}
			out.Hints[kind] = hint{key, name, slot}
			if !req.Want[kind] {
				continue
			}
			stage("%s reconnu · lecture de la batterie", kind)
			if b, ok := readLevel(r.request, slot, name); ok {
				out.Results[kind] = b
				stage("%s · %d %%", kind, b.Percent)
			} else {
				delete(out.Hints, kind)
				stage("%s · pourcentage non disponible", kind)
			}
		}
		r.close()
		writes += r.writes
		replies += r.replies
	}
	if len(out.Results) < len(req.Want) {
		switch {
		case ports == 0:
			out.Error = "Windows n’a autorisé l’ouverture d’aucun canal HID++."
		case writes == 0:
			out.Error = "Les canaux sont ouverts mais les requêtes ne sont pas transmises."
		case replies == 0:
			out.Error = "Aucune réponse HID++. Réveille les appareils, puis réessaie."
		default:
			out.Error = fmt.Sprintf("%d mesure(s) sur %d. Vérifie le détail des échanges USB.", len(out.Results), len(req.Want))
		}
	}
	return out
}
