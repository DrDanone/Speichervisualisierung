package scan

// Summary ist der Füllstand aller Platten zusammen.
type Summary struct {
	Total, Used, Free int64
	Parts             []Part // ein Teil je wirklich gezählter Platte
}

// Part ist der Beitrag einer Platte zur Summe. Liegen mehrere Einträge auf
// derselben Platte, gehören sie zu einem Teil.
type Part struct {
	Names []string // Namen der Einträge, der gezählte zuerst
	Used  int64
}

// Summarize zählt jede Platte einmal: Einträge für denselben Ordner (SameAs)
// oder dasselbe Dateisystem (SharesSpaceWith) kommen nicht doppelt vor. Eine
// nicht erreichbare Platte zählt mit ihrem letzten Stand.
func Summarize(res *Result) Summary {
	var sum Summary
	if res == nil {
		return sum
	}
	index := map[string]int{} // Name der gezählten Platte -> Teil
	var shared []*DiskResult
	for _, d := range res.Disks {
		if !d.HasData() {
			continue
		}
		if firstOnDevice(res, d) != d {
			shared = append(shared, d)
			continue
		}
		index[d.Name] = len(sum.Parts)
		sum.Parts = append(sum.Parts, Part{Names: []string{d.Name}, Used: d.Used})
		sum.Total += d.Total
		sum.Used += d.Used
		sum.Free += d.Free
	}
	for _, d := range shared {
		if i, ok := index[firstOnDevice(res, d).Name]; ok {
			sum.Parts[i].Names = append(sum.Parts[i].Names, d.Name)
		}
	}
	return sum
}

// firstOnDevice folgt den Verweisen bis zu dem Eintrag, der für die Platte
// gezählt wird. Die Zahl der Schritte ist begrenzt, falls Verweise aus
// verschiedenen Ständen im Kreis zeigen.
func firstOnDevice(res *Result, d *DiskResult) *DiskResult {
	for range res.Disks {
		next := res.Disk(d.SharesSpaceWith)
		if d.SharesSpaceWith == "" || !next.HasData() {
			break
		}
		d = next
	}
	return d
}
