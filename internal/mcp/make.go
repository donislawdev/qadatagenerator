package mcp

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
)

type makeInput struct {
	Plan string `json:"plan" need:"" says:"The plan to carry out, such as p1, from the answer of plan_dataset or plan_damage."`
}

// makeFiles carries a plan out. Everything the plan stood on is asked about
// again, because the person may have closed a folder or changed the file since.
func makeFiles(ctx context.Context, c *call, in makeInput) (string, error) {
	made, err := c.plans.find(in.Plan)
	if err != nil {
		return "", err
	}
	if made.into == nil {
		return "", refuse("Plan %s was a check and a preview, so it has no folder to write to. Plan it again with folder.", made.id)
	}
	if _, err := c.folders().place(made.into.full()); err != nil {
		return "", err
	}
	if err := c.unchanged(made); err != nil {
		return "", err
	}
	text, err := c.working(ctx, func(ctx context.Context) (string, error) {
		before := made.into.names()
		said, err := c.runs(ctx, made.command)
		if err != nil && ctx.Err() == nil && len(before) > 0 {
			return "", refusal(err.Error() + "\n" + made.into.full() + " is not empty, and nothing is ever written over here. " +
				"If that is the reason, plan it again with another folder.")
		}
		if err != nil {
			return "", err
		}
		return joined("The files of plan "+made.id+" are in "+made.into.full()+":", made.into.since(before), said), nil
	})
	if errors.Is(err, errTooLong) {
		return "", refusal(err.Error() + " " + made.byHand())
	}
	return text, err
}

// unchanged refuses a plan whose file is not the one the person was shown.
func (c *call) unchanged(made plan) error {
	if made.source == nil {
		return nil
	}
	_, now, err := c.folders().file(made.source.at.full())
	if err != nil {
		return err
	}
	if was := made.source.info; now.Size() != was.Size() || !now.ModTime().Equal(was.ModTime()) {
		return refuse("%s has changed since plan %s was made, so the plan no longer says what would happen. Plan it again.",
			made.source.at.full(), made.id)
	}
	return nil
}

// byHand is how the person does by themselves what takes longer than a call may.
func (p plan) byHand() string {
	const file = "recipe.yaml"
	how := "The person can do it in a terminal, which has no limit. In the folder " + p.command.From
	if p.recipe != "" {
		how += ", with the recipe saved there as " + file
	}
	return how + ": " + p.command.typed(file)
}

// names is what a folder holds at its top, and nothing for one that is not
// there yet.
func (s spot) names() []string {
	var names []string
	_ = s.each(func(entry fs.DirEntry) { names = append(names, entry.Name()) })
	return names
}

// since is what the folder holds that it did not before, with sizes. A run
// never writes over anything, so that is what it wrote.
func (s spot) since(before []string) string {
	var lines []string
	_ = s.each(func(entry fs.DirEntry) {
		if slices.Contains(before, entry.Name()) {
			return
		}
		line := "  " + entry.Name()
		if info, err := entry.Info(); err == nil && !entry.IsDir() {
			line += fmt.Sprintf(" (%d bytes)", info.Size())
		} else {
			line += "/"
		}
		lines = append(lines, line)
	})
	return strings.Join(lines, "\n")
}

type saveInput struct {
	Plan string `json:"plan" need:"" says:"The plan whose recipe to keep, such as p1, from the answer of plan_dataset."`
	Path string `json:"path" need:"" says:"The new file, such as recipes/customers.yaml. A file that is already there is never written over."`
}

func saveRecipe(_ context.Context, c *call, in saveInput) (string, error) {
	made, err := c.plans.find(in.Plan)
	if err != nil {
		return "", err
	}
	if made.recipe == "" {
		return "", refuse("Plan %s damages a file, so it has no recipe. The same thing in a terminal, in the folder %s: %s",
			made.id, made.command.From, made.command.typed(""))
	}
	at, err := c.folders().place(in.Path)
	if err != nil {
		return "", err
	}
	if ending := strings.ToLower(path.Ext(at.inside)); ending != ".yaml" && ending != ".yml" {
		return "", refuse("A recipe is kept in a file ending in .yaml or .yml, and path is %q.", in.Path)
	}
	if err := writeNew(at.full(), made.recipe); err != nil {
		return "", refuse("The recipe was not saved: %s. Give another path.", err)
	}
	command := made.command
	if made.into == nil {
		command = Command{Verb: commandline.Generate, Rest: command.Rest}
	}
	command.From = at.folder
	return "The recipe is in " + at.full() + ". To make the data from it, in a terminal in the folder " + command.From + ": " +
		command.typed(filepath.FromSlash(at.inside)), nil
}

// writeNew writes a file that is not there yet, whole or not at all.
func writeNew(file, text string) error {
	set := store.New(filepath.Dir(file), false)
	defer set.Discard()
	to, err := set.Create(filepath.Base(file))
	if err != nil {
		return err
	}
	if _, err := to.Write([]byte(text)); err != nil {
		return err
	}
	if err := to.Close(); err != nil {
		return err
	}
	return set.Commit()
}
