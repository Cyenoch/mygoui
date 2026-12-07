package gallery

import (
	"fmt"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// formsState is the specimen's caller-owned data. Every control written to a
// pointer lives here so the page keeps its values across frames.
type formsState struct {
	ready bool

	name, email, username, password, bare, bio *ui.Signal[string]
	accountID, disabledSearch                  *ui.Signal[string]
	price, website                             *ui.Signal[string]
	lastEdit                                   *ui.Signal[string]

	otp     form.OTPState
	otpNote string
	search  *ui.Signal[string]

	quantity         form.NumberFieldState
	quantityDisabled form.NumberFieldState

	terms          *ui.Signal[bool]
	partial        *ui.Signal[bool]
	partialChecked *ui.Signal[bool]
	secondaryCheck *ui.Signal[bool]
	features       [3]*ui.Signal[bool]
	checks         form.CheckboxGroupState
	channels       [2]*ui.Signal[bool]

	plan      *ui.Signal[string]
	planRadio form.RadioGroupState[string]
	shipping  *ui.Signal[string]
	shipRadio form.RadioGroupState[string]
	seat      *ui.Signal[string]
	seatRadio form.RadioGroupState[string]
	billing   *ui.Signal[string]
	billRadio form.RadioGroupState[string]

	wifi, bluetooth, airplane, locked *ui.Signal[bool]
	syncPending, syncApplied          *ui.Signal[bool]
	analytics, sync, syncInvalid      *ui.Signal[bool]
	controlSwitch, controlCheckbox    *ui.Signal[bool]
	volume, rangeLow, rangeHigh, zoom *ui.Signal[float64]
	lockedVolume                      *ui.Signal[float64]
}

// initState fills the specimen's defaults once. It is lazy because StateOf
// hands back a zero value on the page's first frame.
func (st *formsState) initState() {
	if st.ready {
		return
	}
	st.ready = true

	st.name = ui.NewSignal("Ada Lovelace")
	st.email = ui.NewSignal("ada@example.com")
	st.username = ui.NewSignal("ada")
	st.password = ui.NewSignal("correct-horse-battery")
	st.bare = ui.NewSignal("")
	st.accountID = ui.NewSignal("acct_1042")
	st.disabledSearch = ui.NewSignal("archived query")
	st.bio = ui.NewSignal("Building native interfaces with MyGo.")
	st.price = ui.NewSignal("499.00")
	st.website = ui.NewSignal("example.com")
	st.lastEdit = ui.NewSignal("Nothing changed yet")

	st.otp.Initial = "1234"
	st.otpNote = "Four of six digits entered."
	st.search = ui.NewSignal("")

	st.quantity.Initial = 2
	st.quantityDisabled.Initial = 8

	st.terms = ui.NewSignal(true)
	st.partial = ui.NewSignal(true)
	st.partialChecked = ui.NewSignal(false)
	st.secondaryCheck = ui.NewSignal(false)
	st.features = [3]*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)}
	st.checks.Items = []*ui.Signal[bool]{st.features[0], st.features[1], st.features[2]}
	st.channels = [2]*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(false)}

	st.plan = ui.NewSignal("pro")
	st.planRadio = form.RadioGroupState[string]{Selected: st.plan}
	st.shipping = ui.NewSignal("")
	st.shipRadio = form.RadioGroupState[string]{Selected: st.shipping}
	st.seat = ui.NewSignal("standard")
	st.seatRadio = form.RadioGroupState[string]{Selected: st.seat}
	st.billing = ui.NewSignal("monthly")
	st.billRadio = form.RadioGroupState[string]{Selected: st.billing}

	st.wifi = ui.NewSignal(true)
	st.bluetooth = ui.NewSignal(false)
	st.airplane = ui.NewSignal(false)
	st.locked = ui.NewSignal(false)
	st.syncPending = ui.NewSignal(false)
	st.syncApplied = ui.NewSignal(false)
	st.analytics = ui.NewSignal(true)
	st.sync = ui.NewSignal(false)
	st.syncInvalid = ui.NewSignal(false)
	st.controlSwitch = ui.NewSignal(false)
	st.controlCheckbox = ui.NewSignal(false)
	st.volume = ui.NewSignal(float64(64))
	st.rangeLow = ui.NewSignal(float64(25))
	st.rangeHigh = ui.NewSignal(float64(75))
	st.zoom = ui.NewSignal(float64(40))
	st.lockedVolume = ui.NewSignal(float64(30))
}

// formsFieldStack keeps fields close to their natural reading width while
// still filling narrow cards.
func formsFieldStack(body func()) ui.Element {
	return ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(520)), style.Gap(theme.Space16)).Children(body)
}

// formsMutedText is a small helper for inline addon text.
func formsMutedText(text string) {
	mygoui.Typography(text, mygoui.TypographyOptions{
		Type: theme.TypeBodySM, Muted: true,
	})
}

// formsExampleDemo adapts one single-variant forms specimen to a named
// ComponentExample demo. The shared field stack keeps the control at a
// readable width inside the example panel.
func formsExampleDemo(body func(st *formsState)) func(s *State) {
	return func(s *State) {
		st := formsPageState(s)
		formsFieldStack(func() { body(st) })
	}
}

// formsFormExampleDefault shows a labelled field group with supporting copy.
func formsFormExampleDefault(st *formsState) {
	form.Form(form.FormOptions{Label: "Account form"}, func() {
		form.FieldGroup(func() {
			form.TextField(form.TextFieldOptions{
				Value:       st.email,
				Label:       "Email",
				Description: "We send account notices here.",
				Required:    true,
				FullWidth:   true,
			})
		})
	})
}

// formsFormExampleInvalid shows the form's top-level failure message.
func formsFormExampleInvalid(st *formsState) {
	form.Form(form.FormOptions{Label: "Account form", Invalid: true}, func() {
		form.FieldGroup(func() {
			form.TextField(form.TextFieldOptions{
				Value:     st.email,
				Label:     "Email",
				Required:  true,
				FullWidth: true,
			})
		})
	})
}

// formsFormExampleActions shows the field actions row under the fields.
func formsFormExampleActions(st *formsState) {
	form.Form(form.FormOptions{Label: "Account form"}, func() {
		form.FieldGroup(func() {
			form.TextField(form.TextFieldOptions{
				Value:     st.email,
				Label:     "Email",
				Required:  true,
				FullWidth: true,
			})
		})
		form.FieldActions(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Submit form", Size: theme.ButtonSmall,
				OnClick: func() { st.lastEdit.Set("Form submitted") },
			}).Key("form-submit-example")
			mygoui.Button(mygoui.ButtonOptions{
				Label:   "Reset",
				Variant: mygoui.ButtonGhost,
				Size:    theme.ButtonSmall,
				OnClick: func() { st.email.Set("ada@example.com") },
			}).Key("form-reset-example")
		})
	})
}

// formsFieldsetExampleDefault groups check boxes under a legend and copy.
func formsFieldsetExampleDefault(st *formsState) {
	form.Fieldset(form.FieldsetOptions{
		Legend:      "Notifications",
		Description: "Choose what we send to your inbox.",
		FullWidth:   true,
	}, func() {
		form.Checkbox(form.CheckboxOptions{
			Checked:     st.terms,
			Label:       "Product updates",
			Description: "New features and fixes.",
		})
		form.Checkbox(form.CheckboxOptions{
			Checked:     st.partialChecked,
			Label:       "Security alerts",
			Description: "Sign-ins and policy changes.",
		})
	})
}

// formsFieldsetExampleDisabled shows a fieldset that disables its controls.
func formsFieldsetExampleDisabled(st *formsState) {
	form.Fieldset(form.FieldsetOptions{
		Legend:      "Managed by your administrator",
		Description: "Administrators control these settings.",
		Disabled:    true,
		FullWidth:   true,
	}, func() {
		form.Checkbox(form.CheckboxOptions{
			Checked:  st.features[0],
			Label:    "Weekly digest",
			Disabled: true,
		})
	})
}

// formsLabelExampleDefault shows the default field label.
func formsLabelExampleDefault(st *formsState) {
	form.Label("Display name", form.LabelOptions{})
}

// formsLabelExampleRequired shows the required marker.
func formsLabelExampleRequired(st *formsState) {
	form.Label("Email address", form.LabelOptions{Required: true})
}

// formsLabelExampleInvalid paints the label with the danger color.
func formsLabelExampleInvalid(st *formsState) {
	form.Label("Account ID", form.LabelOptions{Invalid: true})
}

// formsLabelExampleDisabled dims the label and drops its focus target.
func formsLabelExampleDisabled(st *formsState) {
	form.Label("Managed by your organization", form.LabelOptions{Disabled: true})
}

// formsDescriptionExampleStandalone shows help copy under a label.
func formsDescriptionExampleStandalone(st *formsState) {
	ui.Column().Style(style.Gap(theme.Space4)).Children(func() {
		form.Label("API key", form.LabelOptions{})
		form.Description("Rotate keys every ninety days.")
	})
}

// formsDescriptionExampleField shows the description a field supplies.
func formsDescriptionExampleField(st *formsState) {
	form.Field(form.FieldOptions{
		Label:       "Slug",
		Description: "Appears in the workspace URL.",
	}, func() {
		form.Input(st.username, form.InputOptions{FullWidth: true})
	})
}

// formsDescriptionExampleHidden shows the error replacing the description.
func formsDescriptionExampleHidden(st *formsState) {
	form.Field(form.FieldOptions{
		Label:       "Slug",
		Description: "Appears in the workspace URL.",
		Invalid:     true,
		Error:       "This slug is already taken.",
	}, func() {
		form.Input(st.username, form.InputOptions{Invalid: true, FullWidth: true})
	})
}

// formsFieldErrorExampleStandalone shows validation copy under a label.
func formsFieldErrorExampleStandalone(st *formsState) {
	ui.Column().Style(style.Gap(theme.Space4)).Children(func() {
		form.Label("Email", form.LabelOptions{})
		form.FieldError("Enter an address containing @.")
	})
}

// formsFieldErrorExampleField shows the same copy through a field root.
func formsFieldErrorExampleField(st *formsState) {
	form.Field(form.FieldOptions{
		Label:   "Username",
		Invalid: true,
		Error:   "This username is already taken.",
	}, func() {
		form.Input(st.username, form.InputOptions{Invalid: true, FullWidth: true})
	})
}

// formsErrorMessageExampleCustom shows low-level error copy in a layout.
func formsErrorMessageExampleCustom(st *formsState) {
	ui.Column().Style(style.Gap(theme.Space8)).Children(func() {
		form.Label("Password", form.LabelOptions{Required: true})
		form.Input(st.password, form.InputOptions{
			Password: true, Invalid: true, FullWidth: true,
		})
		form.ErrorMessage("Use at least twelve characters.")
	})
}

// formsErrorMessageExampleForm shows a form-level failure above its fields.
func formsErrorMessageExampleForm(st *formsState) {
	form.Form(form.FormOptions{Label: "Profile", Invalid: true}, func() {
		form.Input(st.name, form.InputOptions{FullWidth: true})
	})
}

// formsInputExampleDefault shows a bare editor with an accessible name.
func formsInputExampleDefault(st *formsState) {
	form.Input(st.bare, form.InputOptions{
		AriaLabel:   "Project name",
		Placeholder: "Bare input without a label",
		FullWidth:   true,
	})
}

// formsInputExampleDescription shows the field composition with help copy.
func formsInputExampleDescription(st *formsState) {
	form.Input(st.username, form.InputOptions{
		Label:       "Username",
		Description: "Letters and digits only.",
		Required:    true,
		FullWidth:   true,
	})
}

// formsInputExampleInvalid shows the danger border and error message.
func formsInputExampleInvalid(st *formsState) {
	form.Input(st.email, form.InputOptions{
		Label:     "Email",
		Invalid:   true,
		Error:     "Enter an address containing @.",
		Variant:   form.ControlSecondary,
		FullWidth: true,
	})
}

// formsInputExamplePassword masks the typed text.
func formsInputExamplePassword(st *formsState) {
	form.Input(st.password, form.InputOptions{
		Label:     "Password",
		Password:  true,
		FullWidth: true,
	})
}

// formsInputExampleDisabled stops editing and dims the surface.
func formsInputExampleDisabled(st *formsState) {
	form.Input(st.accountID, form.InputOptions{
		Label:     "Account ID",
		Disabled:  true,
		FullWidth: true,
	})
}

// formsTextAreaExampleDefault shows the growing multiline editor.
func formsTextAreaExampleDefault(st *formsState) {
	form.TextArea(st.bio, form.TextAreaOptions{
		Label:       "Bio",
		Description: "Grows to six lines, then scrolls.",
		Placeholder: "Tell your team what you are working on",
		MinLines:    3,
		MaxLines:    6,
		FullWidth:   true,
	})
}

// formsTextAreaExampleReadOnly shows selectable but uneditable text.
func formsTextAreaExampleReadOnly(st *formsState) {
	form.TextArea(st.bio, form.TextAreaOptions{
		Label:     "Meeting notes",
		ReadOnly:  true,
		MinLines:  2,
		MaxLines:  4,
		FullWidth: true,
	})
}

// formsTextAreaExampleInvalid shows the danger border and error message.
func formsTextAreaExampleInvalid(st *formsState) {
	form.TextArea(st.bio, form.TextAreaOptions{
		Label:     "Release notes",
		Invalid:   true,
		Error:     "Keep the summary under 400 characters.",
		MinLines:  2,
		FullWidth: true,
	})
}

// formsTextFieldExampleDefault shows the complete field in one call.
func formsTextFieldExampleDefault(st *formsState) {
	form.TextField(form.TextFieldOptions{
		Value:       st.name,
		Label:       "Full name",
		Placeholder: "Ada Lovelace",
		FullWidth:   true,
	})
}

// formsTextFieldExampleDescription adds supporting copy under the label.
func formsTextFieldExampleDescription(st *formsState) {
	form.TextField(form.TextFieldOptions{
		Value:       st.email,
		Label:       "Email",
		Description: "We only use this for account notices.",
		Placeholder: "you@example.com",
		Required:    true,
		FullWidth:   true,
	})
}

// formsTextFieldExampleInvalid shows validation copy from the field.
func formsTextFieldExampleInvalid(st *formsState) {
	form.TextField(form.TextFieldOptions{
		Value:       st.username,
		Label:       "Username",
		Error:       "This username is already taken.",
		Invalid:     true,
		Placeholder: "username",
		FullWidth:   true,
	})
}

// formsTextFieldExamplePassword masks the value with a required label.
func formsTextFieldExamplePassword(st *formsState) {
	form.TextField(form.TextFieldOptions{
		Value:       st.password,
		Label:       "Password",
		Description: "At least twelve characters.",
		Password:    true,
		Required:    true,
		FullWidth:   true,
	})
}

// formsTextFieldExampleDisabled shows a caller-owned value that cannot change.
func formsTextFieldExampleDisabled(st *formsState) {
	form.TextField(form.TextFieldOptions{
		Value:       st.accountID,
		Label:       "Account ID",
		Description: "Managed by your organization.",
		Disabled:    true,
		FullWidth:   true,
	})
}

// formsInputGroupExamplePrefixSuffix shows inline addon regions.
func formsInputGroupExamplePrefixSuffix(st *formsState) {
	form.InputGroup(st.price, form.InputGroupOptions{
		Label:       "Price",
		Description: "List price in US dollars.",
		Placeholder: "0.00",
		FullWidth:   true,
		Prefix: func() {
			formsMutedText("$")
		},
		Suffix: func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label:   "Max",
				Tooltip: "Set the maximum price",
				Variant: mygoui.ButtonGhost,
				Size:    theme.ButtonSmall,
				OnClick: func() { st.price.Set("999.00") },
			}).Key("max-price-example")
		},
	})
}

// formsInputGroupExampleBlock shows full-width rows above and below the editor.
func formsInputGroupExampleBlock(st *formsState) {
	form.InputGroup(st.website, form.InputGroupOptions{
		Label:       "Public URL",
		Description: "Changes apply as soon as you save.",
		Placeholder: "your-workspace",
		FullWidth:   true,
		Prefix: func() {
			formsMutedText("https://")
		},
		Suffix: func() {
			formsMutedText(".mygo.dev")
		},
		BlockPrefix: func() {
			mygoui.Typography("Address preview", mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		},
		BlockSuffix: func() {
			ui.DynamicOn(func() int { return len(st.website.Get()) }, func(n int) {
				formsMutedText(fmt.Sprintf("%d characters", n))
			})
		},
	})
}

// formsInputGroupExampleInvalid paints the danger shell and error message.
func formsInputGroupExampleInvalid(st *formsState) {
	form.InputGroup(st.website, form.InputGroupOptions{
		Label:     "Public URL",
		Invalid:   true,
		Error:     "Enter a workspace name without spaces.",
		FullWidth: true,
		Prefix: func() {
			formsMutedText("https://")
		},
		Suffix: func() {
			formsMutedText(".mygo.dev")
		},
	})
}

// formsOTPExampleDefault shows the six painted code slots.
func formsOTPExampleDefault(st *formsState) {
	form.InputOTP(&st.otp, form.OTPOptions{
		Label:       "Verification code",
		Description: "We sent a six-digit code to ada@example.com.",
		Length:      6,
	})
}

// formsOTPExampleInvalid paints every slot with the danger border.
func formsOTPExampleInvalid(st *formsState) {
	form.InputOTP(&st.otp, form.OTPOptions{
		Label:   "Verification code",
		Invalid: true,
		Error:   "That code is incorrect or expired.",
		Length:  6,
	})
}

// formsOTPExampleDisabled stops editing and dims the slots.
func formsOTPExampleDisabled(st *formsState) {
	form.InputOTP(&st.otp, form.OTPOptions{
		Label:       "Verification code",
		Description: "Confirmed and locked for this session.",
		Length:      6,
		Disabled:    true,
	})
}

// formsSearchFieldExampleDefault shows the search editor and clear action.
func formsSearchFieldExampleDefault(st *formsState) {
	form.SearchField(st.search, form.SearchFieldOptions{
		Label:       "Search components",
		Placeholder: "Search by name",
		FullWidth:   true,
	})
}

// formsSearchFieldExampleInvalid shows the danger border and error message.
func formsSearchFieldExampleInvalid(st *formsState) {
	form.SearchField(st.search, form.SearchFieldOptions{
		Label:     "Filter",
		Invalid:   true,
		Error:     "Enter at least two characters.",
		FullWidth: true,
	})
}

// formsSearchFieldExampleDisabled stops editing and disables the clear action.
func formsSearchFieldExampleDisabled(st *formsState) {
	form.SearchField(st.disabledSearch, form.SearchFieldOptions{
		Label:       "Archived queries",
		Placeholder: "Search past sessions",
		FullWidth:   true,
		Disabled:    true,
	})
}

// formsNumberFieldExampleBounded shows stepper buttons between bounds. The
// field keeps the native library's intrinsic 200 DIP group instead of stretching.
func formsNumberFieldExampleBounded(st *formsState) {
	ui.Column().Style(style.Width(theme.Scale(200))).Children(func() {
		form.NumberField(&st.quantity, form.NumberFieldOptions{
			Label:       "Seats",
			Description: "Between one and twelve, in whole seats.",
			Min:         new(float64(1)),
			Max:         new(float64(12)),
			Step:        1,
		})
	})
}

// formsNumberFieldExampleDisabled stops stepping and typed changes.
func formsNumberFieldExampleDisabled(st *formsState) {
	ui.Column().Style(style.Width(theme.Scale(200))).Children(func() {
		form.NumberField(&st.quantityDisabled, form.NumberFieldOptions{
			Label:       "Seats",
			Description: "Billing controls this value.",
			Min:         new(float64(1)),
			Max:         new(float64(12)),
			Step:        1,
			Disabled:    true,
		})
	})
}

// formsCheckboxExampleDefault shows a single caller-owned check box.
func formsCheckboxExampleDefault(st *formsState) {
	form.Checkbox(form.CheckboxOptions{
		Checked: st.terms,
		Label:   "Release notes",
	})
}

// formsCheckboxExampleSecondary shows the flat secondary control face.
func formsCheckboxExampleSecondary(st *formsState) {
	form.Checkbox(form.CheckboxOptions{
		Checked:     st.secondaryCheck,
		Label:       "Only on Wi-Fi",
		Description: "Uses the flat secondary control face.",
		Variant:     form.ControlSecondary,
	})
}

// formsCheckboxExampleDescription adds supporting copy under the label.
func formsCheckboxExampleDescription(st *formsState) {
	form.Checkbox(form.CheckboxOptions{
		Checked:     st.analytics,
		Label:       "Product updates",
		Description: "Email me when a new version ships.",
	})
}

// formsCheckboxExampleMixed shows the indeterminate mark.
func formsCheckboxExampleMixed(st *formsState) {
	form.Checkbox(form.CheckboxOptions{
		Checked:       st.partialChecked,
		Indeterminate: st.partial,
		Label:         "Parent folder",
		Description:   "Mixed while only some children are selected.",
	})
}

// formsCheckboxExampleInvalid paints the danger control and error.
func formsCheckboxExampleInvalid(st *formsState) {
	form.Checkbox(form.CheckboxOptions{
		Checked:  st.syncInvalid,
		Label:    "Background sync",
		Invalid:  true,
		Error:    "Background sync requires a network connection.",
		Required: true,
	})
}

// formsCheckboxExampleDisabled removes activation and dims the row.
func formsCheckboxExampleDisabled(st *formsState) {
	form.Checkbox(form.CheckboxOptions{
		Checked:  st.locked,
		Label:    "Locked by policy",
		Disabled: true,
	})
}

// formsCheckboxGroupExampleDefault shows related check boxes under one label.
func formsCheckboxGroupExampleDefault(st *formsState) {
	form.CheckboxGroup(form.CheckboxGroupOptions{
		Label:       "Delivery channels",
		Description: "Pick every channel you want to use.",
	}, func() {
		form.Checkbox(form.CheckboxOptions{
			Checked: st.channels[0],
			Label:   "Email",
		}).Key("channel-email-example")
		form.Checkbox(form.CheckboxOptions{
			Checked: st.channels[1],
			Label:   "SMS",
		}).Key("channel-sms-example")
	})
}

// formsCheckboxGroupExampleSelectAll adds the mixed select-all row.
func formsCheckboxGroupExampleSelectAll(st *formsState) {
	form.CheckboxGroup(form.CheckboxGroupOptions{
		Label:          "Notifications",
		State:          &st.checks,
		SelectAllLabel: "All notifications",
	}, func() {
		labels := [3]string{"Product updates", "Weekly digest", "Security alerts"}
		for i := range st.features {
			form.Checkbox(form.CheckboxOptions{
				Checked: st.features[i],
				Label:   labels[i],
			}).Key(fmt.Sprintf("select-all-%d", i))
		}
	})
}

// formsCheckboxGroupExampleHorizontal lays the check boxes in a wrapping row.
func formsCheckboxGroupExampleHorizontal(st *formsState) {
	form.CheckboxGroup(form.CheckboxGroupOptions{
		Label:       "Delivery channels",
		Orientation: form.GroupHorizontal,
	}, func() {
		form.Checkbox(form.CheckboxOptions{
			Checked: st.channels[0],
			Label:   "Email",
		}).Key("horizontal-email")
		form.Checkbox(form.CheckboxOptions{
			Checked: st.channels[1],
			Label:   "SMS",
		}).Key("horizontal-sms")
	})
}

// formsRadioExampleDefault shows one choice inside a live group.
func formsRadioExampleDefault(st *formsState) {
	form.RadioGroup(form.RadioGroupOptions{Label: "Plan"}, func() {
		form.Radio(form.RadioOptions[string]{
			State: &st.planRadio,
			Value: "pro",
			Label: "Pro",
		})
	})
}

// formsRadioExampleDescription adds supporting copy under the choice.
func formsRadioExampleDescription(st *formsState) {
	form.RadioGroup(form.RadioGroupOptions{Label: "Plan"}, func() {
		form.Radio(form.RadioOptions[string]{
			State:       &st.planRadio,
			Value:       "pro",
			Label:       "Pro",
			Description: "Unlimited projects and priority support.",
		})
	})
}

// formsRadioExampleInvalid paints the danger control and error.
func formsRadioExampleInvalid(st *formsState) {
	form.RadioGroup(form.RadioGroupOptions{Label: "Plan"}, func() {
		form.Radio(form.RadioOptions[string]{
			State:   &st.planRadio,
			Value:   "free",
			Label:   "Free",
			Invalid: true,
			Error:   "This plan is unavailable in your region.",
		})
	})
}

// formsRadioExampleDisabled removes selection and dims the row.
func formsRadioExampleDisabled(st *formsState) {
	form.RadioGroup(form.RadioGroupOptions{Label: "Plan"}, func() {
		form.Radio(form.RadioOptions[string]{
			State:    &st.planRadio,
			Value:    "team",
			Label:    "Team",
			Disabled: true,
		})
	})
}

// formsRadioGroupExampleDefault shows the vertical single-choice group.
func formsRadioGroupExampleDefault(st *formsState) {
	form.RadioGroup(form.RadioGroupOptions{
		Label:       "Plan",
		Description: "Change at any time.",
		FullWidth:   true,
	}, func() {
		plans := []struct{ value, label string }{
			{"free", "Free"},
			{"pro", "Pro"},
			{"team", "Team"},
		}
		for _, plan := range plans {
			form.Radio(form.RadioOptions[string]{
				State: &st.planRadio,
				Value: plan.value,
				Label: plan.label,
			}).Key("group-plan-" + plan.value)
		}
	})
}

// formsRadioGroupExampleHorizontal lays the choices in a wrapping row.
func formsRadioGroupExampleHorizontal(st *formsState) {
	form.RadioGroup(form.RadioGroupOptions{
		Label:       "Billing",
		Orientation: form.GroupHorizontal,
		FullWidth:   true,
	}, func() {
		for _, choice := range []struct{ value, label string }{
			{"monthly", "Monthly"},
			{"yearly", "Yearly"},
		} {
			form.Radio(form.RadioOptions[string]{
				State: &st.billRadio,
				Value: choice.value,
				Label: choice.label,
			}).Key("group-billing-" + choice.value)
		}
	})
}

// formsRadioGroupExampleInvalid marks the group and each radio invalid.
func formsRadioGroupExampleInvalid(st *formsState) {
	form.RadioGroup(form.RadioGroupOptions{
		Label:       "Shipping",
		Description: "Choose a delivery speed.",
		Orientation: form.GroupHorizontal,
		Invalid:     true,
		Error:       "Choose a shipping speed to continue.",
		FullWidth:   true,
	}, func() {
		for _, choice := range []struct{ value, label string }{
			{"standard", "Standard"},
			{"express", "Express"},
		} {
			form.Radio(form.RadioOptions[string]{
				State:   &st.shipRadio,
				Value:   choice.value,
				Label:   choice.label,
				Invalid: true,
			}).Key("group-shipping-" + choice.value)
		}
	})
}

// formsRadioGroupExampleDisabled disables the group and dims it.
func formsRadioGroupExampleDisabled(st *formsState) {
	form.RadioGroup(form.RadioGroupOptions{
		Label:       "Seat type",
		Description: "Fixed by your contract.",
		Orientation: form.GroupHorizontal,
		Disabled:    true,
		FullWidth:   true,
	}, func() {
		for _, choice := range []struct{ value, label string }{
			{"standard", "Standard"},
			{"accessible", "Accessible"},
		} {
			form.Radio(form.RadioOptions[string]{
				State:    &st.seatRadio,
				Value:    choice.value,
				Label:    choice.label,
				Disabled: true,
			}).Key("group-seat-" + choice.value)
		}
	})
}

// formsSwitchExampleDefault shows an on/off row with supporting copy.
func formsSwitchExampleDefault(st *formsState) {
	form.Switch(form.SwitchOptions{
		On:          st.wifi,
		Label:       "Wi-Fi",
		Description: "Connect automatically on known networks.",
	})
}

// formsSwitchExampleSizes shows the three track sizes.
func formsSwitchExampleSizes(st *formsState) {
	ui.Column().Style(style.Gap(theme.Space12)).Children(func() {
		form.Switch(form.SwitchOptions{
			On: st.bluetooth, Label: "Small", Size: form.SwitchSmall,
		})
		form.Switch(form.SwitchOptions{
			On: st.wifi, Label: "Medium",
		})
		form.Switch(form.SwitchOptions{
			On: st.airplane, Label: "Large", Size: form.SwitchLarge,
		})
	})
}

// formsSwitchExampleLabelBefore puts the label before the track.
func formsSwitchExampleLabelBefore(st *formsState) {
	form.Switch(form.SwitchOptions{
		On:            st.bluetooth,
		Label:         "Bluetooth",
		LabelPosition: form.SwitchLabelBefore,
	})
}

// formsSwitchExampleInvalid marks the row invalid and shows its error.
func formsSwitchExampleInvalid(st *formsState) {
	form.Switch(form.SwitchOptions{
		On:      st.syncInvalid,
		Label:   "Background sync",
		Invalid: true,
		Error:   "Background sync requires a network connection.",
	})
}

// formsSwitchExampleLoading holds the value while a change is pending.
func formsSwitchExampleLoading(st *formsState) {
	ui.Column().Style(style.Gap(theme.Space12)).Children(func() {
		form.Switch(form.SwitchOptions{
			On: st.syncApplied, Label: "Sync across devices", LoadingFunc: st.syncPending.Get,
		})
		form.Switch(form.SwitchOptions{On: st.syncPending, Label: "Loading"}).Key("loading-driver")
	})
}

// formsSwitchExampleDisabled removes activation and dims the row.
func formsSwitchExampleDisabled(st *formsState) {
	form.Switch(form.SwitchOptions{
		On:       st.locked,
		Label:    "Locked by policy",
		Disabled: true,
	})
}

// formsSwitchGroupExampleDefault shows a vertical group under one label.
func formsSwitchGroupExampleDefault(st *formsState) {
	form.SwitchGroup(form.SwitchGroupOptions{
		Label:       "Privacy",
		Description: "Applies to every workspace you belong to.",
		FullWidth:   true,
	}, func() {
		form.Switch(form.SwitchOptions{
			On:          st.analytics,
			Label:       "Usage analytics",
			Description: "Share anonymous performance data.",
		}).Key("privacy-analytics")
		form.Switch(form.SwitchOptions{
			On:          st.sync,
			Label:       "Sync settings",
			Description: "Keep preferences across devices.",
		}).Key("privacy-sync")
	})
}

// formsSwitchGroupExampleHorizontal lays the group in a wrapping row.
func formsSwitchGroupExampleHorizontal(st *formsState) {
	form.SwitchGroup(form.SwitchGroupOptions{
		Label:       "Privacy",
		Orientation: form.GroupHorizontal,
		FullWidth:   true,
	}, func() {
		form.Switch(form.SwitchOptions{
			On: st.analytics, Label: "Usage analytics",
		}).Key("horizontal-analytics")
		form.Switch(form.SwitchOptions{
			On: st.sync, Label: "Sync settings",
		}).Key("horizontal-sync")
	})
}

// formsSwitchGroupExampleDisabled disables every switch and dims the group.
func formsSwitchGroupExampleDisabled(st *formsState) {
	form.SwitchGroup(form.SwitchGroupOptions{
		Label:       "Managed by policy",
		Description: "Your administrator controls both switches.",
		Orientation: form.GroupHorizontal,
		Disabled:    true,
		FullWidth:   true,
	}, func() {
		form.Switch(form.SwitchOptions{
			On: st.locked, Label: "Auto-update", Disabled: true,
		}).Key("policy-auto-update")
		form.Switch(form.SwitchOptions{
			On: st.syncInvalid, Label: "Diagnostics", Disabled: true,
		}).Key("policy-diagnostics")
	})
}

// formsControlFieldExampleSwitch shows a switch trailing the whole row.
func formsControlFieldExampleSwitch(st *formsState) {
	form.ControlField(form.ControlFieldOptions{
		Checked:     st.controlSwitch,
		Label:       "Auto-save",
		Description: "Save drafts a moment after you stop typing.",
		Kind:        form.ControlFieldSwitch,
	})
}

// formsControlFieldExampleCheckbox shows a check box trailing the whole row.
func formsControlFieldExampleCheckbox(st *formsState) {
	form.ControlField(form.ControlFieldOptions{
		Checked:     st.controlCheckbox,
		Label:       "Offline mode",
		Description: "Keep the last synced copy on this device.",
		Kind:        form.ControlFieldCheckbox,
	})
}

// formsControlFieldExampleInvalid paints the danger indicator and error.
func formsControlFieldExampleInvalid(st *formsState) {
	form.ControlField(form.ControlFieldOptions{
		Checked:     st.controlCheckbox,
		Label:       "Offline mode",
		Description: "Keep the last synced copy on this device.",
		Kind:        form.ControlFieldCheckbox,
		Invalid:     true,
		Error:       "Offline mode needs a downloaded workspace.",
	})
}

// formsSliderExampleDefault shows a single thumb with labelled marks.
func formsSliderExampleDefault(st *formsState) {
	form.Slider(form.SliderOptions{
		State:       form.SliderState{Value: st.volume},
		Label:       "Volume",
		Description: "Marks show the soft, balanced and loud stops.",
		Min:         0,
		Max:         100,
		Step:        5,
		Marks: []form.SliderMark{
			{Value: 0, Label: "0"},
			{Value: 50, Label: "50"},
			{Value: 100, Label: "100"},
		},
		Format: func(v float64) string { return fmt.Sprintf("%.0f%%", v) },
	})
}

// formsSliderExampleRange shows the ordered two-thumb track.
func formsSliderExampleRange(st *formsState) {
	form.Slider(form.SliderOptions{
		State:       form.SliderState{Low: st.rangeLow, High: st.rangeHigh},
		Label:       "Price range",
		Description: "Thumbs stay ordered; drag either end.",
		Min:         0,
		Max:         100,
		Step:        5,
		Format:      func(v float64) string { return fmt.Sprintf("$%.0f", v) },
	})
}

// formsSliderExampleVertical shows the vertical single-thumb track.
func formsSliderExampleVertical(st *formsState) {
	ui.Column().Style(style.Width(theme.Scale(160))).Children(func() {
		form.Slider(form.SliderOptions{
			State:    form.SliderState{Value: st.zoom},
			Label:    "Zoom",
			Min:      0,
			Max:      100,
			Step:     10,
			Vertical: true,
			Height:   theme.Scale(160),
		})
	})
}

// formsSliderExampleDisabled stops dragging and keyboard changes.
func formsSliderExampleDisabled(st *formsState) {
	form.Slider(form.SliderOptions{
		State:       form.SliderState{Value: st.lockedVolume},
		Label:       "Locked level",
		Description: "Set by your administrator.",
		Min:         0,
		Max:         100,
		Step:        10,
		Disabled:    true,
	})
}
