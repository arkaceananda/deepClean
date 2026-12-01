package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	guiapp "deepClean/cmd/deepclean-gui/app"
	"deepClean/internal/core"
)

var results []core.FileInfo

func openPath(p string) {
	_ = exec.Command("xdg-open", p).Start()
}

func main() {
	a := app.New()
	w := a.NewWindow("deepClean")

	pathEntry := widget.NewEntry()
	pathEntry.SetText("/")
	daysEntry := widget.NewEntry()
	daysEntry.SetText("90")
	minEntry := widget.NewEntry()
	minEntry.SetText("1")
	riskSelect := widget.NewSelect([]string{"all", "safe", "caution", "risky"}, nil)
	riskSelect.SetSelected("all")

	progress := widget.NewProgressBarInfinite()
	progress.Hide()
	status := widget.NewLabel("")

	table := widget.NewTable(
		func() (int, int) { return len(results), 5 },
		func() fyne.CanvasObject {
			// default cell; overridden by col in UpdateCell via container? We'll handle in CreateCell by col unknown here.
			return widget.NewLabel("")
		},
		func(id widget.TableCellID, o fyne.CanvasObject) {},
	)
	// We need per-column create; use a custom table with CreateCell func capturing col? widget.NewTable only one CreateCell.
	// Instead build table with 5 cols and handle in UpdateCell; CreateCell returns container with all? Simpler: use container per cell.
	_ = table

	// Use a list-based approach instead for actions.
	var list *widget.List
	list = widget.NewList(
		func() int { return len(results) },
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewLabel("size"),
				widget.NewLabel("risk"),
				widget.NewLabel("date"),
				widget.NewButton("path", nil),
				widget.NewButton("del", nil),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			if i >= len(results) {
				return
			}
			f := results[i]
			c := o.(*fyne.Container)
			last := f.Atime
			if last.IsZero() {
				last = f.ModTime
			}
			c.Objects[0].(*widget.Label).SetText(core.FormatSize(f.Size))
			c.Objects[1].(*widget.Label).SetText(f.Risk)
			c.Objects[2].(*widget.Label).SetText(last.Format("2006-01-02"))
			pb := c.Objects[3].(*widget.Button)
			pb.SetText(f.Path)
			pb.OnTapped = func() { openPath(f.Path) }
			db := c.Objects[4].(*widget.Button)
			db.SetText("Delete")
			db.OnTapped = func() {
				dialog.ShowConfirm("Delete", "Delete "+f.Path+"?", func(ok bool) {
					if !ok {
						return
					}
					if err := os.Remove(f.Path); err != nil {
						status.SetText("Delete error: " + err.Error())
						return
					}
					// remove from results
					results = append(results[:i], results[i+1:]...)
					list.Refresh()
					status.SetText("Deleted")
				}, w)
			}
		},
	)

	scanBtn := widget.NewButton("Scan", nil)
	var scanBtnPtr *widget.Button
	scanBtnPtr = scanBtn
	scanBtn.OnTapped = func() {
		scanBtnPtr.Disable()
		progress.Show()
		status.SetText("Scanning...")
		go func() {
			days, _ := strconv.Atoi(daysEntry.Text)
			minSize, _ := strconv.ParseFloat(minEntry.Text, 64)
			out, err := guiapp.NewApp().Scan(pathEntry.Text, days, minSize, riskSelect.Selected)
			fyne.Do(func() {
				progress.Hide()
				scanBtnPtr.Enable()
				if err != nil {
					status.SetText("Error: " + err.Error())
					return
				}
				results = out
				list.Refresh()
				status.SetText("Found " + strconv.Itoa(len(results)) + " files")
			})
		}()
	}

	exportBtn := widget.NewButton("Export JSON", func() {
		dialog.ShowFileSave(func(uc fyne.URIWriteCloser, err error) {
			if err != nil || uc == nil {
				return
			}
			defer uc.Close()
			b, _ := json.MarshalIndent(results, "", "  ")
			_, _ = uc.Write(b)
			status.SetText("Exported JSON")
		}, w)
	})

	form := container.NewVBox(
		widget.NewLabel("Path"), pathEntry,
		widget.NewLabel("Days"), daysEntry,
		widget.NewLabel("Min size (MB)"), minEntry,
		widget.NewLabel("Risk"), riskSelect,
		scanBtn,
		progress,
		status,
		exportBtn,
		widget.NewLabel("Results"), list,
	)
	w.SetContent(form)
	w.Resize(fyne.NewSize(900, 700))
	w.ShowAndRun()
}
