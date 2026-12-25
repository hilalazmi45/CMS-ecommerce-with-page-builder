package inertia

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/goravel/framework/facades"
)

const entry = "resources/js/app.tsx"

type chunk struct {
	File           string   `json:"file"`
	CSS            []string `json:"css"`
	Imports        []string `json:"imports"`
	DynamicImports []string `json:"dynamicImports"`
}

type prefetchLink struct {
	Rel           string `json:"rel"`
	As            string `json:"as"`
	Href          string `json:"href"`
	FetchPriority string `json:"fetchpriority"`
}

var prefetchCache struct {
	sync.Mutex
	version string
	script  template.HTML
}

// assetTags returns the Vite tags plus Laravel's "waterfall" page prefetch.
func assetTags() (template.HTML, error) {
	vite := facades.Vite()
	tags, err := vite.Tags(entry)
	if err != nil {
		return "", err
	}
	if vite.IsRunningHot() {
		return vite.ReactRefresh() + tags, nil
	}

	prefetchCache.Lock()
	defer prefetchCache.Unlock()

	if version := vite.ManifestHash(); prefetchCache.version != version {
		script, err := prefetchScript(string(tags))
		if err != nil {
			return "", err
		}
		prefetchCache.version, prefetchCache.script = version, script
	}

	return tags + prefetchCache.script, nil
}

func prefetchScript(loaded string) (template.HTML, error) {
	vite := facades.Vite()
	raw, err := os.ReadFile(facades.App().PublicPath(filepath.Join(vite.BuildDirectory(), vite.ManifestFilename())))
	if err != nil {
		return "", err
	}

	var manifest map[string]chunk
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return "", err
	}

	links := []prefetchLink{}
	for _, file := range prefetchFiles(manifest, entry) {
		href := "/" + vite.BuildDirectory() + "/" + file
		if strings.Contains(loaded, href) {
			continue
		}
		as := "script"
		if strings.HasSuffix(file, ".css") {
			as = "style"
		}
		links = append(links, prefetchLink{Rel: "prefetch", As: as, Href: href, FetchPriority: "low"})
	}

	list, err := json.Marshal(links)
	if err != nil {
		return "", err
	}

	return template.HTML(fmt.Sprintf(prefetchLoader, list)), nil
}

// prefetchFiles lists every file reachable through the entry's dynamic imports.
func prefetchFiles(manifest map[string]chunk, entry string) []string {
	var files []string
	seenChunk, seenFile := map[string]bool{}, map[string]bool{}

	add := func(file string) {
		if !seenFile[file] {
			seenFile[file] = true
			files = append(files, file)
		}
	}

	var walk func(c chunk)
	walk = func(c chunk) {
		add(c.File)
		for _, imports := range [][]string{c.Imports, c.DynamicImports} {
			for _, name := range imports {
				if !seenChunk[name] {
					seenChunk[name] = true
					walk(manifest[name])
				}
			}
		}
		for _, css := range c.CSS {
			add(css)
		}
	}

	for _, name := range manifest[entry].DynamicImports {
		if file := manifest[name].File; strings.HasSuffix(file, ".js") || strings.HasSuffix(file, ".css") {
			walk(manifest[name])
		}
	}

	return files
}

// Same loader Laravel emits for Vite::prefetch(concurrency: 3).
const prefetchLoader = `
<script>
window.addEventListener('load', () => window.setTimeout(() => {
    const makeLink = (asset) => {
        const link = document.createElement('link')
        Object.keys(asset).forEach((attribute) => link.setAttribute(attribute, asset[attribute]))
        return link
    }
    const loadNext = (assets, count) => window.setTimeout(() => {
        count = Math.min(count, assets.length)
        if (count === 0) return
        const fragment = new DocumentFragment
        while (count > 0) {
            const link = makeLink(assets.shift())
            fragment.append(link)
            count--
            if (assets.length) {
                link.onload = () => loadNext(assets, 1)
                link.onerror = () => loadNext(assets, 1)
            }
        }
        document.head.append(fragment)
    })
    loadNext(%s, 3)
}))
</script>`
