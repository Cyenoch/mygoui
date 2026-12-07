package gallery

import (
	"fmt"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/overlay"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// overlaysState owns every open flag on the page. The toast manager is held
// here as a mutable value because ToastState retains identities and payloads;
// the page keeps a stable pointer to this state through StateOf.
type overlaysState struct {
	modalOpen         *ui.Signal[bool]
	modalSize         *ui.Signal[overlay.ModalSize]
	preventDismiss    *ui.Signal[bool]
	modalNote         *ui.Signal[string]
	modalPreventOpen  *ui.Signal[bool]
	modalBackdropOpen *ui.Signal[bool]
	modalBackdrop     *ui.Signal[overlay.ModalBackdrop]

	alertOpen       *ui.Signal[bool]
	alertResult     *ui.Signal[string]
	alertInfoOpen   *ui.Signal[bool]
	alertInfoResult *ui.Signal[string]

	drawerOpen       *ui.Signal[bool]
	drawerSide       *ui.Signal[overlay.DrawerSide]
	drawerNote       *ui.Signal[string]
	drawerDetailOpen *ui.Signal[bool]

	sheetOpen     *ui.Signal[bool]
	sheetTallOpen *ui.Signal[bool]
	dialogOpen    *ui.Signal[bool]

	popoverOpen     *ui.Signal[bool]
	popoverEdgeOpen *ui.Signal[bool]
	flyoutOpen      *ui.Signal[bool]
	flyoutName      *ui.Signal[string]

	toasts    overlay.ToastState
	toastTop  *ui.Signal[bool]
	toastNote *ui.Signal[string]
	toastRev  *ui.Signal[int]
	updatePct int
}

func (st *overlaysState) ensure() {
	if st.modalOpen != nil {
		return
	}
	st.modalOpen = ui.NewSignal(false)
	st.modalSize = ui.NewSignal(overlay.ModalSize(0))
	st.preventDismiss = ui.NewSignal(false)
	st.modalNote = ui.NewSignal("")
	st.modalPreventOpen = ui.NewSignal(false)
	st.modalBackdropOpen = ui.NewSignal(false)
	st.modalBackdrop = ui.NewSignal(overlay.ModalBackdrop(0))
	st.alertOpen = ui.NewSignal(false)
	st.alertResult = ui.NewSignal("")
	st.alertInfoOpen = ui.NewSignal(false)
	st.alertInfoResult = ui.NewSignal("")
	st.drawerOpen = ui.NewSignal(false)
	st.drawerSide = ui.NewSignal(overlay.DrawerSide(0))
	st.drawerNote = ui.NewSignal("")
	st.drawerDetailOpen = ui.NewSignal(false)
	st.sheetOpen = ui.NewSignal(false)
	st.sheetTallOpen = ui.NewSignal(false)
	st.dialogOpen = ui.NewSignal(false)
	st.popoverOpen = ui.NewSignal(false)
	st.popoverEdgeOpen = ui.NewSignal(false)
	st.flyoutOpen = ui.NewSignal(false)
	st.flyoutName = ui.NewSignal("")
	st.toastTop = ui.NewSignal(false)
	st.toastNote = ui.NewSignal("")
	st.toastRev = ui.NewSignal(0)
}

func modalSizeName(size overlay.ModalSize) string {
	switch size {
	case overlay.ModalExtraSmall:
		return "Extra small"
	case overlay.ModalSmall:
		return "Small"
	case overlay.ModalLarge:
		return "Large"
	case overlay.ModalExtraLarge:
		return "Extra large"
	case overlay.ModalCover:
		return "Cover"
	case overlay.ModalFull:
		return "Full screen"
	}
	return "Medium"
}

func drawerSideName(side overlay.DrawerSide) string {
	switch side {
	case overlay.DrawerTop:
		return "Top"
	case overlay.DrawerLeft:
		return "Left"
	case overlay.DrawerRight:
		return "Right"
	}
	return "Bottom"
}

func shortcutRow(label, keys string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(theme.Space8)).Children(func() {
		mygoui.Typography(label, mygoui.TypographyOptions{Type: theme.TypeBodySM})
		mygoui.Kbd(mygoui.KbdOptions{Keys: []string{keys}})
	})
}

func toastPlacement(top bool) overlay.ToastPlacement {
	if top {
		return overlay.ToastTop
	}
	return overlay.ToastBottom
}

// modalSizesExample opens the shared modal at every size.
func modalSizesExample(st *overlaysState) {
	st.ensure()
	c := ui.Current()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space12)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
			for _, size := range []overlay.ModalSize{
				overlay.ModalExtraSmall, overlay.ModalSmall, overlay.ModalMedium,
				overlay.ModalLarge, overlay.ModalExtraLarge, overlay.ModalCover,
				overlay.ModalFull,
			} {
				label := modalSizeName(size)
				mygoui.Button(mygoui.ButtonOptions{
					Label:   "Open " + label + " modal",
					Variant: mygoui.ButtonSecondary,
					Size:    theme.ButtonSmall,
					OnClick: func() {
						st.modalSize.Set(size)
						st.modalOpen.Set(true)
					},
				}).Key(label)
			}
		})
		ui.DynamicOn(st.modalNote.Get, func(note string) {
			if note == "" {
				note = "open a size to inspect the panel and footer"
			}
			mygoui.Chip(mygoui.ChipOptions{Label: note, Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft})
		})
	})

	ui.DynamicOn(st.modalSize.Get, func(size overlay.ModalSize) {
		overlay.Modal(st.modalOpen, overlay.ModalOptions{
			Size:        size,
			Title:       modalSizeName(size) + " modal",
			Description: "A scrollable panel with a two-action footer.",
			OnDismiss:   func() { st.modalNote.Set("modal dismissed") },
			Body: func() {
				mygoui.Paragraph("The body scrolls when the window is short and focus stays inside the panel.", true)
				ui.Row().Style(s.Wrap(true), s.Gap(theme.Space8)).Children(func() {
					mygoui.Chip(mygoui.ChipOptions{Label: "Scrollable body", Variant: mygoui.ChipSoft})
					mygoui.Chip(mygoui.ChipOptions{Label: modalSizeName(size), Variant: mygoui.ChipSoft})
				})
			},
			Footer: func() {
				winSize := c.Size()
				ui.DynamicOn(func() bool { return winSize.Get().Width < 640 }, func(narrow bool) {
					mygoui.Button(mygoui.ButtonOptions{
						Label: "Cancel", Variant: mygoui.ButtonTertiary, FullWidth: narrow,
						OnClick: func() {
							st.modalOpen.Set(false)
							st.modalNote.Set("modal cancelled")
						},
					})
					mygoui.Button(mygoui.ButtonOptions{
						Label: "Save changes", Variant: mygoui.ButtonPrimary, FullWidth: narrow,
						OnClick: func() {
							st.modalOpen.Set(false)
							st.modalNote.Set("changes saved from the " + modalSizeName(size) + " modal")
						},
					})
				})
			},
		})
	})
}

// modalDismissExample keeps the backdrop and Escape inert.
func modalDismissExample(st *overlaysState) {
	st.ensure()
	c := ui.Current()
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Open protected modal", Variant: mygoui.ButtonSecondary,
			OnClick: func() {
				st.modalPreventOpen.Set(true)
				st.modalNote.Set("backdrop and Escape are now ignored")
			},
		})
		mygoui.ToggleButton(mygoui.ToggleButtonOptions{
			Label:    "Prevent dismiss",
			Variant:  mygoui.ToggleGhost,
			Selected: st.preventDismiss,
		})
	})
	ui.DynamicOn(st.preventDismiss.Get, func(prevent bool) {
		overlay.Modal(st.modalPreventOpen, overlay.ModalOptions{
			Title:          "Unsaved changes",
			Description:    "Backdrop presses and Escape are ignored while the switch is on.",
			PreventDismiss: prevent,
			Body: func() {
				mygoui.Paragraph("Close the panel with its own button, or turn the switch off first.", true)
			},
			Footer: func() {
				winSize := c.Size()
				ui.DynamicOn(func() bool { return winSize.Get().Width < 640 }, func(narrow bool) {
					mygoui.Button(mygoui.ButtonOptions{
						Label: "Keep editing", Variant: mygoui.ButtonPrimary, FullWidth: narrow,
						OnClick: func() { st.modalPreventOpen.Set(false) },
					})
				})
			},
		})
	})
}

// modalBackdropExample switches between the blur and transparent backdrops.
func modalBackdropExample(st *overlaysState) {
	st.ensure()
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		for _, variant := range []overlay.ModalBackdrop{
			overlay.ModalBackdropBlur, overlay.ModalBackdropTransparent,
		} {
			label := "Blur"
			if variant == overlay.ModalBackdropTransparent {
				label = "Transparent"
			}
			mygoui.Button(mygoui.ButtonOptions{
				Label:   "Open " + label + " backdrop",
				Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
				OnClick: func() {
					st.modalBackdrop.Set(variant)
					st.modalBackdropOpen.Set(true)
				},
			}).Key(label)
		}
	})
	ui.DynamicOn(st.modalBackdrop.Get, func(backdrop overlay.ModalBackdrop) {
		overlay.Modal(st.modalBackdropOpen, overlay.ModalOptions{
			Backdrop:    backdrop,
			Title:       "Backdrop variant",
			Description: "The backdrop changes what is visible behind the panel.",
			Body: func() {
				mygoui.Paragraph("A blur dims and blurs the page; a transparent backdrop leaves it visible.", true)
			},
		})
	})
}

// alertDestructiveExample asks for an explicit destructive confirmation.
func alertDestructiveExample(st *overlaysState) {
	st.ensure()
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label:   "Delete project",
				Icon:    lucide.Trash(),
				Variant: mygoui.ButtonDangerSoft,
				OnClick: func() { st.alertOpen.Set(true) },
			})
			ui.DynamicOn(st.alertResult.Get, func(result string) {
				if result != "" {
					mygoui.Chip(mygoui.ChipOptions{
						Label: result, Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft,
					})
				}
			})
		})
	})
	overlay.AlertDialog(st.alertOpen, overlay.AlertDialogOptions{
		Status:      mygoui.ColorDanger,
		Title:       "Delete project?",
		Description: "This removes every deployment and cannot be undone.",
		CancelLabel: "Keep project",
		ActionLabel: "Delete permanently",
		Destructive: true,
		OnCancel:    func() { st.alertResult.Set("Project kept") },
		OnAction:    func() { st.alertResult.Set("Project deleted") },
		Body: func() {
			mygoui.Paragraph("Members lose access immediately. Backups are retained for 30 days.", true)
		},
	})
}

// alertInfoExample confirms a non-destructive action.
func alertInfoExample(st *overlaysState) {
	st.ensure()
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label:   "Publish release",
				Variant: mygoui.ButtonSecondary,
				OnClick: func() { st.alertInfoOpen.Set(true) },
			})
			ui.DynamicOn(st.alertInfoResult.Get, func(result string) {
				if result != "" {
					mygoui.Chip(mygoui.ChipOptions{
						Label: result, Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft,
					})
				}
			})
		})
	})
	overlay.AlertDialog(st.alertInfoOpen, overlay.AlertDialogOptions{
		Status:      mygoui.ColorAccent,
		Title:       "Publish release?",
		Description: "The build becomes available to every workspace.",
		CancelLabel: "Not yet",
		ActionLabel: "Publish now",
		OnCancel:    func() { st.alertInfoResult.Set("Release left unpublished") },
		OnAction:    func() { st.alertInfoResult.Set("Release published") },
	})
}

// drawerEdgesExample opens the same panel from each window edge.
func drawerEdgesExample(st *overlaysState) {
	st.ensure()
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
			for _, side := range []overlay.DrawerSide{
				overlay.DrawerLeft, overlay.DrawerRight, overlay.DrawerTop, overlay.DrawerBottom,
			} {
				mygoui.Button(mygoui.ButtonOptions{
					Label:   "Open " + drawerSideName(side) + " drawer",
					Variant: mygoui.ButtonSecondary,
					Size:    theme.ButtonSmall,
					OnClick: func() {
						st.drawerSide.Set(side)
						st.drawerOpen.Set(true)
					},
				}).Key(drawerSideName(side))
			}
		})
		ui.DynamicOn(st.drawerNote.Get, func(note string) {
			if note == "" {
				note = "choose an edge to open the drawer"
			}
			mygoui.Chip(mygoui.ChipOptions{Label: note, Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft})
		})
	})
	ui.DynamicOn(st.drawerSide.Get, func(side overlay.DrawerSide) {
		overlay.Drawer(st.drawerOpen, overlay.DrawerOptions{
			Side:        side,
			Title:       drawerSideName(side) + " drawer",
			Description: "Edge panel with a focus trap and a caller-owned open flag.",
			Width:       theme.Scale(360),
			Height:      theme.Scale(320),
			Handle:      true,
			ShowClose:   true,
			OnDismiss:   func() { st.drawerNote.Set(drawerSideName(side) + " drawer dismissed") },
			Body: func() {
				mygoui.Paragraph("Drag the edge, press Escape or use Close.", true)
			},
		})
	})
}

// drawerDetailExample adds a handle and a footer action.
func drawerDetailExample(st *overlaysState) {
	st.ensure()
	c := ui.Current()
	mygoui.Button(mygoui.ButtonOptions{
		Label: "Open filters drawer", Variant: mygoui.ButtonSecondary,
		OnClick: func() { st.drawerDetailOpen.Set(true) },
	})
	overlay.Drawer(st.drawerDetailOpen, overlay.DrawerOptions{
		Side:        overlay.DrawerBottom,
		Title:       "Filters",
		Description: "A bottom drawer with a drag handle.",
		Height:      theme.Scale(280),
		Handle:      true,
		ShowClose:   true,
		Body: func() {
			mygoui.Paragraph("Drag the edge, press Escape or apply filters.", true)
		},
		Footer: func() {
			winSize := c.Size()
			ui.DynamicOn(func() bool { return winSize.Get().Width < 640 }, func(narrow bool) {
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Apply filters", Variant: mygoui.ButtonPrimary, FullWidth: narrow,
					OnClick: func() { st.drawerDetailOpen.Set(false) },
				})
			})
		},
	})
}

// sheetFooterExample pairs the sheet with a footer action.
func sheetFooterExample(st *overlaysState) {
	st.ensure()
	c := ui.Current()
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
		mygoui.Button(mygoui.ButtonOptions{
			Label:   "Open bottom sheet",
			Variant: mygoui.ButtonSecondary,
			OnClick: func() { st.sheetOpen.Set(true) },
		})
		mygoui.Typography("Drag the handle down, press the backdrop or press Escape.", mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
	overlay.BottomSheet(st.sheetOpen, overlay.BottomSheetOptions{
		Title:       "Quick actions",
		Description: "The native bottom sheet surface.",
		Body: func() {
			mygoui.Paragraph("The sheet floats 16 DIPs from the window edges, caps at 85% of its height and follows the handle as you drag it.", true)
			ui.Row().Style(s.Wrap(true), s.Gap(theme.Space8)).Children(func() {
				mygoui.Chip(mygoui.ChipOptions{Label: "Duplicate", Variant: mygoui.ChipSoft})
				mygoui.Chip(mygoui.ChipOptions{
					Label: "Delete", Color: mygoui.ColorDanger, Variant: mygoui.ChipSoft,
				})
			})
		},
		Footer: func() {
			winSize := c.Size()
			ui.DynamicOn(func() bool { return winSize.Get().Width < 640 }, func(narrow bool) {
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Close sheet", Variant: mygoui.ButtonPrimary, FullWidth: narrow,
					OnClick: func() { st.sheetOpen.Set(false) },
				})
			})
		},
	})
}

// sheetTallExample fixes the panel height and hides the handle.
func sheetTallExample(st *overlaysState) {
	st.ensure()
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Open tall sheet", Variant: mygoui.ButtonSecondary,
			OnClick: func() { st.sheetTallOpen.Set(true) },
		})
		mygoui.Typography("A fixed height with no handle and no swipe.", mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
	overlay.BottomSheet(st.sheetTallOpen, overlay.BottomSheetOptions{
		Title:      "Fixed-height sheet",
		Height:     theme.Scale(320),
		HideHandle: true,
		Body: func() {
			mygoui.Paragraph("The panel keeps its height regardless of its content; the backdrop, Escape and the close button dismiss it.", true)
		},
	})
}

// dialogFooterExample is the smaller centered surface with actions.
func dialogFooterExample(st *overlaysState) {
	st.ensure()
	c := ui.Current()
	mygoui.Button(mygoui.ButtonOptions{
		Label:   "Open dialog",
		Variant: mygoui.ButtonSecondary,
		OnClick: func() { st.dialogOpen.Set(true) },
	})
	overlay.Dialog(st.dialogOpen, overlay.DialogOptions{
		Title:       "Rename workspace",
		Description: "The new name appears in navigation and invitations.",
		Width:       theme.Scale(420),
		Body: func() {
			mygoui.Paragraph("Changes apply to this workspace.", true)
			mygoui.Chip(mygoui.ChipOptions{Label: "24 DIP padding", Variant: mygoui.ChipSoft})
		},
		Footer: func() {
			winSize := c.Size()
			ui.DynamicOn(func() bool { return winSize.Get().Width < 640 }, func(narrow bool) {
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Close dialog", Variant: mygoui.ButtonTertiary, FullWidth: narrow,
					OnClick: func() { st.dialogOpen.Set(false) },
				})
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Rename", Variant: mygoui.ButtonPrimary, FullWidth: narrow,
					OnClick: func() { st.dialogOpen.Set(false) },
				})
			})
		},
	})
}

// popoverArrowExample anchors an arrowed panel below its trigger.
func popoverArrowExample(st *overlaysState) {
	st.ensure()
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		anchor := mygoui.Button(mygoui.ButtonOptions{
			Label:   "Show keyboard shortcuts",
			Icon:    lucide.Info(),
			Variant: mygoui.ButtonSecondary,
			OnClick: func() { st.popoverOpen.Set(!st.popoverOpen.Peek()) },
		})
		overlay.Popover(anchor, st.popoverOpen, overlay.PopoverOptions{
			Title:       "Keyboard shortcuts",
			Description: "A compact anchored panel.",
			Arrow:       true,
			Width:       theme.Scale(320),
			Placement:   mygoui.Placement{Side: mygoui.SideBottom, Align: mygoui.AlignStart},
			Body: func() {
				ui.Column().Style(s.Gap(theme.Space6)).Children(func() {
					shortcutRow("Open command menu", "\u2318K")
					shortcutRow("Toggle sidebar", "\u2318B")
					shortcutRow("Close popover", "Esc")
				})
			},
			Footer: func() {
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Got it", Variant: mygoui.ButtonPrimary, Size: theme.ButtonSmall,
					OnClick: func() { st.popoverOpen.Set(false) },
				})
			},
		})
	})
}

// popoverEdgeExample places its panel at the right edge without an arrow.
func popoverEdgeExample(st *overlaysState) {
	st.ensure()
	anchor := mygoui.Button(mygoui.ButtonOptions{
		Label:   "Show edge popover",
		Variant: mygoui.ButtonSecondary,
		OnClick: func() { st.popoverEdgeOpen.Set(!st.popoverEdgeOpen.Peek()) },
	})
	overlay.Popover(anchor, st.popoverEdgeOpen, overlay.PopoverOptions{
		Title:     "Edge placement",
		Arrow:     false,
		Width:     theme.Scale(260),
		Placement: mygoui.Placement{Side: mygoui.SideRight, Align: mygoui.AlignEnd},
		Body: func() {
			mygoui.Paragraph("The panel prefers the right edge and aligns its end with the trigger.", true)
		},
	})
}

// tooltipPlacementExample anchors a tip at each side.
func tooltipPlacementExample(_ *overlaysState) {
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
		for _, placement := range []struct {
			label string
			place mygoui.Placement
		}{
			{"Top tip", mygoui.Placement{Side: mygoui.SideTop, Align: mygoui.AlignCenter}},
			{"Right tip", mygoui.Placement{Side: mygoui.SideRight, Align: mygoui.AlignCenter}},
			{"Bottom tip", mygoui.Placement{Side: mygoui.SideBottom, Align: mygoui.AlignCenter}},
			{"Left tip", mygoui.Placement{Side: mygoui.SideLeft, Align: mygoui.AlignCenter}},
		} {
			placement := placement
			anchor := mygoui.Button(mygoui.ButtonOptions{
				Label: placement.label, Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
			})
			overlay.Tooltip(anchor, overlay.TooltipOptions{
				Text: placement.label, Placement: placement.place,
			})
		}
	})
}

// tooltipRichExample shows arrowed rich content.
func tooltipRichExample(_ *overlaysState) {
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
		anchor := mygoui.Button(mygoui.ButtonOptions{
			Label:   "Copy share link",
			Icon:    lucide.Copy(),
			Variant: mygoui.ButtonSecondary,
		})
		overlay.Tooltip(anchor, overlay.TooltipOptions{
			Arrow:     true,
			Placement: mygoui.Placement{Side: mygoui.SideTop, Align: mygoui.AlignCenter},
			Content: func() {
				ui.Column().Style(s.Gap(theme.Space4)).Children(func() {
					mygoui.Typography("Copy share link", mygoui.TypographyOptions{Type: theme.TypeBodySM})
					shortcutRow("Expires in 7 days", "\u2318C")
				})
			},
		})
	})
}

func (st *overlaysState) showToast(o overlay.ToastOptions) {
	o.Timeout = -1
	o.Placement = toastPlacement(st.toastTop.Peek())
	prevClose := o.OnClose
	o.OnClose = func() {
		if prevClose != nil {
			prevClose()
		}
		st.toastRev.Set(st.toastRev.Peek() + 1)
	}
	overlay.Toast(&st.toasts, o)
	st.toastRev.Set(st.toastRev.Peek() + 1)
}

// toastVariantsExample fires each visual variant.
func toastVariantsExample(st *overlaysState) {
	st.ensure()
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Default toast", Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
				OnClick: func() {
					st.showToast(overlay.ToastOptions{
						Title:       "Draft saved",
						Description: "Your changes are available offline.",
					})
				},
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Accent toast", Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
				OnClick: func() {
					st.showToast(overlay.ToastOptions{
						Title:       "New version available",
						Description: "Reload to pick up mygoui 0.5.", Variant: overlay.ToastAccent,
					})
				},
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Success toast", Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
				OnClick: func() {
					st.showToast(overlay.ToastOptions{
						Title:       "Invite sent",
						Description: "Ada will receive an email shortly.", Variant: overlay.ToastSuccess,
					})
				},
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Warning toast", Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
				OnClick: func() {
					st.showToast(overlay.ToastOptions{
						Title:       "Storage almost full",
						Description: "92% of the workspace quota is used.", Variant: overlay.ToastWarning,
					})
				},
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Danger toast", Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
				OnClick: func() {
					st.showToast(overlay.ToastOptions{
						Title:       "Deploy failed",
						Description: "The build exited with status 1.", Variant: overlay.ToastDanger,
					})
				},
			})
		})
		ui.DynamicOn(func() int {
			_ = st.toastRev.Get()
			return len(st.toasts.Items())
		}, func(count int) {
			mygoui.Chip(mygoui.ChipOptions{
				Label: fmt.Sprintf("%d toast(s) retained", count),
				Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft,
			})
		})
	})
}

// toastActionsExample adds an inline action and an in-place update.
func toastActionsExample(st *overlaysState) {
	st.ensure()
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Action toast", Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
				OnClick: func() {
					st.showToast(overlay.ToastOptions{
						Title:       "Invite sent",
						Description: "Undo the invitation within 30 seconds.",
						Action:      "Undo",
						OnAction: func() {
							st.toastNote.Set("undo pressed; invitation revoked")
							st.showToast(overlay.ToastOptions{
								Title:       "Invitation revoked",
								Description: "Ada no longer has pending access.",
								Variant:     overlay.ToastSuccess,
							})
						},
					})
				},
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Update toast", Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
				OnClick: func() {
					st.updatePct += 25
					if st.updatePct > 100 {
						st.updatePct = 25
					}
					st.showToast(overlay.ToastOptions{
						ID: "demo-update", Title: fmt.Sprintf("Uploading\u2026 %d%%", st.updatePct),
						Description: "The same ID updates this toast in place.",
						Variant:     overlay.ToastAccent,
					})
				},
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Dismiss update", Variant: mygoui.ButtonTertiary, Size: theme.ButtonSmall,
				OnClick: func() {
					st.toasts.Dismiss("demo-update")
					st.toastNote.Set("upload toast dismissed")
				},
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Dismiss all toasts", Variant: mygoui.ButtonTertiary, Size: theme.ButtonSmall,
				OnClick: func() {
					for _, item := range st.toasts.Items() {
						st.toasts.Dismiss(item.ID)
					}
					st.toastNote.Set("all toasts dismissed")
				},
			})
		})
		ui.DynamicOn(st.toastNote.Get, func(note string) {
			if note != "" {
				mygoui.Typography(note, mygoui.TypographyOptions{
					Type: theme.TypeBodyXS, Muted: true,
				})
			}
		})
	})
}

// toastPlacementExample moves the whole region to the top edge.
func toastPlacementExample(st *overlaysState) {
	st.ensure()
	mygoui.ToggleButton(mygoui.ToggleButtonOptions{
		Label:    "Anchor toasts at top",
		Variant:  mygoui.ToggleGhost,
		Selected: st.toastTop,
		OnChange: func(top bool) {
			st.showToast(overlay.ToastOptions{
				ID: "demo-placement", Title: "Toast region moved",
				Description: "New toasts anchor at the " + map[bool]string{true: "top", false: "bottom"}[top] + " edge.",
				Variant:     overlay.ToastDefault,
			})
		},
	})
}
