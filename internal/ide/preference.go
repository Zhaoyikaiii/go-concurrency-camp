package ide

import (
	"context"
	"fmt"

	"concurrency.camp/internal/history"
	"concurrency.camp/internal/i18n"
)

func Configured(ctx context.Context, root, file string) (Services, error) {
	saved, err := history.EditorPreference(ctx, root)
	if err != nil {
		return Services{}, err
	}
	return Discover(ctx, root, file).Resolve(saved), nil
}

func (d Inventory) Save(ctx context.Context, root, id string) (Services, error) {
	if id == "auto" {
		id = ""
	} else if _, found := d.Find(id); !found {
		return Services{}, fmt.Errorf(i18n.Text("config.editor.unavailable"), id)
	}
	if err := history.SaveEditorPreference(ctx, root, id); err != nil {
		return Services{}, err
	}
	return d.Resolve(id), nil
}
