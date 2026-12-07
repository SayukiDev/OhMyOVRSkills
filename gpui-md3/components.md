# gpui-kit-material コンポーネント別の使用例

リポジトリ (commit 898ae35, v0.5.0) の rustdoc から抜き出した例。見出しは `crates/material/src/components/` 内の出典 `ファイル:行`。
`use gpui_kit::{prelude::*, *};` は省略してある。`InputState` は `gpui_kit::base::input`、`SliderState` は `gpui_kit::base::slider` にある。

## app_bar.rs:201

```rust
use gpui_kit_material::{icons::Symbol, prelude::*};

let scroll_offset = 0.; // how far the content under the bar has scrolled, in dp
let bar = TopAppBar::new("app-bar", TopAppBarVariant::LargeFlexible)
    .title("Trail guide")
    .navigation_icon(IconButton::new("back", Symbol::ARROW_BACK, "Back"))
    .action(IconButton::new("map", Symbol::MAP, "Show map"))
    .action(IconButton::new("save", Symbol::BOOKMARK, "Save trail"))
    // A flexible bar collapses as the content scrolls under it.
    .scroll_offset(scroll_offset);

```

## app_bar.rs:574

```rust
use gpui_kit_material::{icons::Symbol, prelude::*};

let scrolling_down = false; // the caller's, from its content's scroll
let bar = BottomAppBar::new("note-actions", "Actions")
    .action(IconButton::new("checklist", Symbol::CHECK_BOX, "New checklist"))
    .action(IconButton::new("drawing", Symbol::BRUSH, "New drawing"))
    .fab(Fab::new("new-note", Symbol::ADD, "New note"))
    .visible(!scrolling_down);

```

## avatar.rs:52

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

let person = Avatar::new("ada", "Ada Lovelace").monogram("AL");
let pet = Avatar::new("pet", "Biscuit")
    .icon(Symbol::PETS)
    .size(56.)
    .selected(true);

```

## badge.rs:108

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

let inbox = Badge::large("unread", "120")
    .max_count(99)
    // The 24dp icon sits 8dp inside the 40dp button.
    .inset(8.)
    .anchor(IconButton::new("inbox", Symbol::INBOX, "Inbox, 99+ unread"));
let new = Badge::small("new").color(BadgeColor::Primary);
assert_eq!(Badge::large("count", "120").max_count(99).text().as_deref(), Some("99+"));

```

## button.rs:618

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

let save = MaterialButton::new("save")
    .variant(ButtonVariant::Tonal)
    .button_size(ButtonSize::Medium)
    .icon(Symbol::CHECK)
    .on_click(|_, _window, _cx| println!("Saved"))
    .child("Save");
let favorite = MaterialButton::new("favorite")
    .toggle(true)
    .selected(false)
    .on_change(|selected, _, _window, _cx| println!("Favorite: {selected}"))
    .child("Favorite");

```

## button_group.rs:74

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

let view = ConnectedButtonGroup::new("view", "View")
    .options([("day", "Day"), ("week", "Week"), ("month", "Month")])
    .icon("day", Symbol::TODAY)
    .selected("week")
    .on_change(|value, _window, _cx| println!("Show the {value}"));
let style = ConnectedButtonGroup::new("style", "Text style")
    .selection(GroupSelection::Multi)
    .options([("bold", "Bold"), ("italic", "Italic")])
    .selected_values(["bold"])
    .on_toggle(|value, on, _window, _cx| println!("{value}: {on}"));

```

## caption.rs:149

```rust
let _ = gpui_kit_material::components::CaptionLabels::default();

```

## carousel.rs:278

```rust
use gpui_kit_material::prelude::*;

let item = CarouselItem::new()
    .content(img("harbor.jpg").size_full())
    .label("Harbor Pier")
    .supporting("Australia");

```

## carousel.rs:480

```rust
use gpui_kit_material::prelude::*;

let places = [("harbor.jpg", "Harbor Pier"), ("fjord.jpg", "Fjord Morning")];
let carousel = MaterialCarousel::new("places", "Places")
    .layout(CarouselLayout::Hero)
    .current(0)
    .on_change(|index, _window, _cx| println!("Showing item {index}"))
    .items(places.into_iter().map(|(photo, name)| {
        CarouselItem::new().content(img(photo).size_full()).label(name)
    }));

```

## checkbox.rs:149

```rust
use gpui_kit_material::prelude::*;

let terms = MaterialCheckbox::new("terms", "I accept the terms")
    .show_label(true)
    .checked(true)
    .on_change(|state, _window, _cx| {
        println!("Accepted: {}", *state == CheckboxState::Checked);
    });
let all = MaterialCheckbox::new("all", "Select all").state(CheckboxState::Indeterminate);

```

## chip_set.rs:22

```rust
use gpui_kit_material::prelude::*;

let rules = ChipSelection { multiple: false, required: true };
let mut selected = [true, false, false];
assert!(rules.apply(&mut selected, 1, true));
assert_eq!(selected, [false, true, false]);
// The last selected chip stays selected.
assert!(!rules.apply(&mut selected, 1, false));

```

## chip_set.rs:69

```rust
use gpui_kit_material::prelude::*;

let item = ChipSetItem::new("tomato", InputChip::new("tomato", "Tomato"))
    .drag_preview(|_window, _cx| {
        InputChip::new("tomato-dragged", "Tomato").dragged(true).into_any_element()
    });

```

## chip_set.rs:130

```rust
use gpui_kit_material::prelude::*;

let categories = ["Shoes", "Bags", "Hats"];
let set = ChipSet::new("categories", "Categories")
    .items(categories.into_iter().enumerate().map(|(index, label)| {
        let chip = FilterChip::new(("category", index), label)
            .on_toggle(move |on, _window, _cx| println!("{label}: {on}"));
        ChipSetItem::new(label, chip)
    }))
    .on_reorder(|from, to, _window, _cx| println!("Move {from} to {to}"));

```

## chips.rs:481

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

let chip = AssistChip::new("calendar", "Add to calendar")
    .icon(Symbol::EVENT)
    .elevated(true)
    .on_click(|_, _window, _cx| println!("Added"));

```

## chips.rs:521

```rust
use gpui_kit_material::prelude::*;

let chip = FilterChip::new("vegan", "Vegan")
    .selected(true)
    .on_toggle(|selected, _window, _cx| println!("Vegan: {selected}"));

```

## chips.rs:566

```rust
use gpui_kit_material::prelude::*;

let chip = InputChip::new("ada", "Ada Lovelace")
    .avatar(Avatar::new("ada-avatar", "Ada Lovelace").monogram("A").size(24.))
    .on_remove("Remove Ada Lovelace", |_window, _cx| println!("Removed"));

```

## chips.rs:614

```rust
use gpui_kit_material::prelude::*;

let chip = SuggestionChip::new("reply", "Sounds good!")
    .on_click(|_, _window, _cx| println!("Replied"));

```

## date_picker.rs:149

```rust
use gpui_kit_material::prelude::*;
use std::rc::Rc;

let s = SharedString::new_static;
let labels = DatePickerLabels {
    title: s("Select date"),
    confirm: s("OK"),
    cancel: s("Cancel"),
    headline: Rc::new(|date: Date| date.strftime("%a, %b %-d").to_string().into()),
    // …and every other string and formatter, from the app's locale.
}
// Type dates as DD/MM/YYYY.
.date_format(DateFormat::DayMonthYear);
let date = Date::new(2025, 8, 17).unwrap();
assert_eq!((labels.format_input)(date), "17/08/2025");

```

## date_picker.rs:302

```rust
use gpui_kit_material::prelude::*;

struct Trip {
    dates: Entity<DatePickerState>,
}

impl Trip {
    fn new(cx: &mut Context<Self>) -> Self {
        let start = Date::new(2025, 8, 17).ok();
        let dates = cx.new(|cx| {
            DatePickerState::new(date_picker_labels(), today(), cx)
                .range()
                .selection(DateSelection::Range(start, None))
                .close_on_selection(true)
        });
        Self { dates }
    }
}

```

## date_picker.rs:976

```rust
use gpui_kit_material::prelude::*;

struct Booking {
    picker: Entity<DatePickerState>,
    date: DateSelection,
    open: bool,
}

impl Render for Booking {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let (confirm, cancel) = (cx.weak_entity(), cx.weak_entity());
        let picker = DatePicker::new("date", &self.picker)
            .on_confirm(move |date, _, cx| {
                let _ = confirm.update(cx, |this, cx| {
                    (this.date, this.open) = (date, false);
                    cx.notify();
                });
            })
            .on_cancel(move |_, cx| {
                let _ = cancel.update(cx, |this, cx| {
                    this.open = false;
                    cx.notify();
                });
            });
        PickerDialog::new("date-dialog", self.open, picker)
    }
}

```

## date_picker.rs:2157

```rust
use gpui_kit_material::prelude::*;

struct Form {
    picker: Entity<DatePickerState>,
    open: bool,
}

impl Render for Form {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let view = cx.weak_entity();
        PickerDialog::new("dialog", self.open, DatePicker::new("date", &self.picker))
            .on_dismiss(move |_, cx| {
                let _ = view.update(cx, |this, cx| {
                    this.open = false;
                    cx.notify();
                });
            })
    }
}

```

## dialog.rs:134

```rust
use gpui_kit_material::prelude::*;

struct Draft {
    discarding: bool,
}

impl Render for Draft {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let view = cx.entity();
        let cancel = cx.listener(|this, _: &ClickEvent, _, cx| {
            this.discarding = false;
            cx.notify();
        });
        MaterialDialog::new("discard-dialog")
            .modal(self.discarding)
            .headline("Discard draft?")
            .supporting_text("Discarding removes it permanently.")
            .action(material_button("cancel", ButtonVariant::Text).child("Cancel").on_click(cancel))
            .on_dismiss(move |_, cx| {
                view.update(cx, |this, cx| {
                    this.discarding = false;
                    cx.notify();
                })
            })
    }
}

```

## divider.rs:49

```rust
use gpui_kit_material::prelude::*;

let between = MaterialDivider::new("between");
let inset = MaterialDivider::new("inset")
    .variant(DividerVariant::Inset)
    .inset_start(rem(72.));
let headed = MaterialDivider::new("recent").subhead("Recent");
let beside = MaterialDivider::new("beside").orientation(DividerOrientation::Vertical);

```

## fab.rs:216

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

let create = Fab::new("create", Symbol::ADD, "Create")
    .color(FabColor::TertiaryContainer)
    .size(FabSize::Large)
    // Float at the bottom end of the nearest positioned ancestor.
    .position(FabPosition::BottomEnd)
    .on_click(|_, _window, _cx| println!("Create"));

```

## fab.rs:312

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

let scrolled = true;
let compose = ExtendedFab::new("compose", Symbol::EDIT, "Compose")
    .expanded(!scrolled)
    .position(FabPosition::BottomEnd)
    .on_click(|_, _window, _cx| println!("Compose"));
let save = ExtendedFab::label_only("save", "Save draft").lowered(true);

```

## fab_menu.rs:122

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

let archive = FabMenuItem::new("archive", Symbol::ARCHIVE, "Archive")
    .on_click(|_, _window, _cx| println!("Archived"));
let snooze = FabMenuItem::label_only("snooze", "Snooze");

```

## fab_menu.rs:222

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

struct Inbox {
    open: bool,
}

impl Render for Inbox {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let close = cx.listener(|this, _: &ClickEvent, _, cx| {
            this.open = false;
            cx.notify();
        });
        FabMenu::new("actions", Symbol::EDIT, "Message actions")
            .open(self.open)
            .on_toggle(cx.listener(|this, open: &bool, _, cx| {
                this.open = *open;
                cx.notify();
            }))
            .item(FabMenuItem::new("reply", Symbol::REPLY, "Reply").on_click(close))
            .item(FabMenuItem::new("forward", Symbol::FORWARD, "Forward"))
    }
}

```

## feedback.rs:843

```rust
use gpui_kit_material::prelude::*;

let trip = MaterialCard::new("trip", CardVariant::Outlined)
    .accessibility_label("Trip to Lisbon")
    .on_click(|_, _window, _cx| println!("Open the trip"))
    .child(div().p(rem(16.)).child("Trip to Lisbon"));
let pinned = MaterialCard::new("note", CardVariant::Filled).draggable(true);

```

## icon_button.rs:71

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

let settings = IconButton::new("settings", Symbol::SETTINGS, "Settings")
    .on_click(|_, _window, _cx| println!("Open settings"));
let favorite = IconButton::new("favorite", Symbol::FAVORITE, "Favorite")
    .variant(IconButtonVariant::Tonal)
    .toggle(true)
    .selected(true)
    .selected_icon(Symbol::FAVORITE.icon().filled(true))
    .on_change(|selected, _, _window, _cx| println!("Favorite: {selected}"));

```

## list.rs:204

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

let item = ListItem::new("walk", "Morning walk")
    .supporting("Make a little time for yourself")
    .leading(ListLeading::Icon(Symbol::DIRECTIONS_WALK.into()))
    .trailing_text("5 min")
    .divider(true)
    .on_click(|_, _window, _cx| println!("Open"));
let contact = ListItem::new("ada", "Ada Lovelace")
    .leading(ListLeading::Monogram("A".into()))
    .trailing(ListTrailing::Checkbox(true));

```

## loading_indicator.rs:219

```rust
use gpui_kit_material::prelude::*;

// Indeterminate, on its round container.
let loading = LoadingIndicator::new("loading", "Loading your content").contained(true);
// Determinate and larger: 70% of the way to the soft burst.
let refresh = LoadingIndicator::new("refresh", "Pull to refresh")
    .size(96.)
    .progress(Some(0.7));

```

## menu.rs:501

```rust
use gpui_kit_material::{icons::Symbol, prelude::*};

let icon = |symbol: Symbol| symbol.icon().component().size(rem(20.));
// Expressive groups, 2dp apart; a baseline menu divides items instead.
let menu = MaterialMenu::new("edit-menu")
    .group(MenuGroup::new().items([
        MaterialMenuItem::new("Cut").leading(icon(Symbol::CONTENT_CUT)),
        MaterialMenuItem::new("Copy").leading(icon(Symbol::CONTENT_COPY)),
    ]))
    .group(MenuGroup::new().item(
        MaterialMenuItem::new("Select all").on_click(|_, _, _| println!("Select all")),
    ))
    .density(MenuDensity::Dense);

```

## menu.rs:1267

```rust
use gpui_kit_material::prelude::*;

struct Editor {
    menu_open: bool,
}

impl Render for Editor {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let button = material_button("format", ButtonVariant::Tonal).child("Format");
        let menu = MaterialMenu::new("format-menu")
            .items([MaterialMenuItem::new("Bold"), MaterialMenuItem::new("Italic")]);
        MenuPopup::new("format-popup", button, menu)
            .open(self.menu_open)
            .on_open_change(cx.listener(|this, open: &bool, _, cx| {
                this.menu_open = *open;
                cx.notify();
            }))
    }
}

```

## menu.rs:1886

```rust
use gpui_kit_material::prelude::*;

let focus: FocusHandle = cx.focus_handle(); // the row's, kept by its view
let menu = ContextMenuHandle::default(); // kept by the view too
let row = div()
    .relative()
    .track_focus(&focus)
    .child(
        MaterialContextMenu::new("row-menu", |_, _| {
            MaterialMenu::new("row-menu-items").item(MaterialMenuItem::new("Rename"))
        })
        .trigger(&focus)
        .handle(&menu),
    )
    .child(row_content);
// A command opens it with `menu.open(cx)`; a "more" button's click
// handler calls `menu.toggle_at(event, cx)`.

```

## menu.rs:2301

```rust
use gpui_kit_material::prelude::*;

struct Order {
    fruit: Option<usize>,
    open: bool,
}

impl Render for Order {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        ExposedDropdown::new("fruit", "Fruit")
            .options(["Apple", "Banana", "Cherry"])
            .selected(self.fruit)
            .open(self.open)
            .on_open_change(cx.listener(|this, open: &bool, _, cx| {
                this.open = *open;
                cx.notify();
            }))
            .on_select(cx.listener(|this, index: &usize, _, cx| {
                (this.fruit, this.open) = (Some(*index), false);
                cx.notify();
            }))
    }
}

```

## navigation.rs:96

```rust
use gpui_kit_material::{icons::Symbol, prelude::*};

// Built once, when the view is created: resolving the icons allocates.
let destinations = vec![
    NavItem::new("inbox", "Inbox", NavIcon::symbol(Symbol::INBOX))
        .badge(NavBadge::Large("3".into())),
    NavItem::new("sent", "Sent", NavIcon::symbol(Symbol::SEND)),
    NavItem::new("drafts", "Drafts", NavIcon::symbol(Symbol::DRAFT)).badge(NavBadge::Small),
];
assert_eq!(destinations[1].value(), "sent");

```

## navigation.rs:661

```rust
use gpui_kit_material::prelude::*;

struct Mail {
    destinations: Vec<NavItem>,
    destination: SharedString,
}

impl Render for Mail {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        NavigationBar::new("navigation", "Mail navigation")
            .items(self.destinations.iter().cloned())
            .selected(self.destination.clone())
            .adaptive(true)
            .on_change(cx.listener(|this, value: &SharedString, _, cx| {
                this.destination = value.clone();
                cx.notify();
            }))
    }
}

```

## navigation.rs:879

```rust
use gpui_kit_material::{icons::Symbol, prelude::*};

struct Clock {
    destinations: Vec<NavItem>,
    destination: SharedString,
    expanded: bool,
}

impl Render for Clock {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let menu = IconButton::new("rail-menu", Symbol::MENU, "Expand navigation").on_click(
            cx.listener(|this, _: &ClickEvent, _, cx| {
                this.expanded = !this.expanded;
                cx.notify();
            }),
        );
        NavigationRail::new("rail", "Main navigation")
            .items(self.destinations.iter().cloned())
            .selected(self.destination.clone())
            .expanded(self.expanded)
            .menu(menu)
            .on_change(cx.listener(|this, value: &SharedString, _, cx| {
                this.destination = value.clone();
                cx.notify();
            }))
    }
}

```

## navigation_drawer.rs:165

```rust
use gpui_kit_material::prelude::*;

struct Photos {
    destinations: Vec<NavItem>,
    destination: SharedString,
    drawer_open: bool,
}

impl Render for Photos {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let view = cx.entity();
        NavigationDrawer::new("drawer", "Main navigation")
            .headline("Photos")
            .items(self.destinations.iter().cloned())
            .section(0, "Library")
            .selected(self.destination.clone())
            .modal(true)
            .open(self.drawer_open)
            .on_change(cx.listener(|this, value: &SharedString, _, cx| {
                this.destination = value.clone();
                cx.notify();
            }))
            // Escape and the scrim close a modal drawer.
            .on_dismiss(move |_, cx| {
                view.update(cx, |this, cx| {
                    this.drawer_open = false;
                    cx.notify();
                })
            })
    }
}

```

## navigation_suite.rs:66

```rust
use gpui_kit_material::prelude::*;

let form = |width| {
    navigation_suite_type(
        WindowSizeClass::of(width, 800.),
        Some(WindowWidthClass::Large),
        NavigationSuiteType::Drawer,
    )
};
assert_eq!(form(360.), NavigationSuiteType::BarCompact);
assert_eq!(form(800.), NavigationSuiteType::RailCollapsed);
assert_eq!(form(1300.), NavigationSuiteType::Drawer);

```

## navigation_suite.rs:106

```rust
use gpui_kit_material::prelude::*;

let suite = NavigationSuite::new("suite", "Main")
    .items([
        NavItem::new("home", "Home", NavIcon::new("home", "home")),
        NavItem::new("mail", "Mail", NavIcon::new("mail", "mail")),
    ])
    .selected("home")
    .expanded_type(NavigationSuiteType::RailExpanded);

```

## pane_logic.rs:225

```rust
use gpui_kit_material::prelude::*;

// One pane at a time: the list, then the detail, then back.
let mut navigator = PaneNavigator::<u32>::list_detail();
assert!(navigator.is_expanded(PaneRole::Secondary));
navigator.navigate_to(PaneRole::Primary, Some(7));
assert!(navigator.is_expanded(PaneRole::Primary));
assert_eq!(navigator.content_key(), Some(&7));
navigator.navigate_back(BackNavigationBehavior::default());
assert!(navigator.is_expanded(PaneRole::Secondary));

```

## pane_scaffold.rs:676

```rust
use gpui_kit_material::prelude::*;

let feed = FeedLayout::new("stories");
assert_eq!(feed_metrics(360., 1.).columns, 1);
assert_eq!(feed_metrics(1000., 1.).columns, 3);

```

## pull_to_refresh.rs:320

```rust
use gpui_kit_material::prelude::*;

let list = PullToRefresh::new("inbox", "Refreshing the inbox")
    .indicator(PullToRefreshIndicator::LoadingIndicator)
    .on_refresh(|_, _| { /* start the work and set `refreshing` */ });

```

## radio.rs:146

```rust
use gpui_kit_material::prelude::*;

let express = MaterialRadio::new("express", "Express delivery")
    .visible_label(true)
    .selected(true)
    .on_change(|_, _window, _cx| println!("Express chosen"));

```

## radio.rs:379

```rust
use gpui_kit_material::prelude::*;

let theme = MaterialRadioGroup::new("theme", "Theme")
    .option("Light", true)
    .option("Dark", true)
    .option("Follow the system", false)
    .selected(Some(1))
    .on_change(|index, _window, _cx| println!("Theme {index}"));

```

## radio.rs:514

```rust
use gpui_kit_material::prelude::*;

let selected = 1;
let swatches = CustomRadioGroup::new("accent", "Accent color")
    .options(["Red", "Green"].into_iter().enumerate().map(|(index, name)| {
        gpui_base::Radio::new(("accent", index))
            .accessibility_label(name)
            .size(px(40.))
            .rounded_full()
            .when(index == selected, |radio| radio.border_2())
    }))
    .selected(Some(selected))
    .on_change(|index, _window, _cx| println!("Accent {index}"));

```

## search.rs:149

```rust
use gpui_kit_material::{icons::Symbol, prelude::*};

struct Messages {
    query: Entity<InputState>,
}

impl Messages {
    fn new(window: &mut Window, cx: &mut Context<Self>) -> Self {
        let query = cx.new(|cx| InputState::new(window, cx).placeholder("Search messages"));
        Self { query }
    }
}

impl Render for Messages {
    fn render(&mut self, _: &mut Window, _: &mut Context<Self>) -> impl IntoElement {
        SearchField::new(&self.query)
            .leading(Symbol::SEARCH.icon().component())
            .field_style(SearchFieldStyle::Surface)
    }
}

```

## search.rs:542

```rust
use gpui_kit_material::{icons::Symbol, prelude::*};

struct Places {
    query: Entity<InputState>,
    expanded: bool,
}

impl Render for Places {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let bar = SearchField::new(&self.query).leading(Symbol::SEARCH.icon().component());
        SearchView::new("places", bar)
            .expanded(self.expanded)
            .expand_on_focus(true)
            .collapse_on_blur(true)
            .on_expanded_change(cx.listener(|this, expanded: &bool, _, cx| {
                this.expanded = *expanded;
                cx.notify();
            }))
            .suggestion(SearchSuggestion::new("Paris").supporting_text("France"))
            .suggestion(SearchSuggestion::new("Tokyo").supporting_text("Japan"))
    }
}

```

## sheets.rs:111

```rust
use gpui_kit_material::prelude::*;

let open = true; // the caller's state
let details = MaterialSideSheet::new("details")
    .open(open)
    .modal(true)
    .edge(SideSheetEdge::Start)
    .width(rem(280.))
    .headline("Filters")
    .close_button("Close sheet")
    .child(div().px(rem(24.)).child("Narrow results by date and owner."))
    .action(material_button("apply", ButtonVariant::Filled).child("Apply"))
    // The close button, Escape and the scrim ask the caller to close it.
    .on_dismiss(|_, _| println!("Close the sheet"));

```

## sheets.rs:681

```rust
use gpui_kit_material::prelude::*;

struct Photo {
    sheet: BottomSheetDetent,
}

impl Render for Photo {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let view = cx.entity();
        MaterialBottomSheet::new("share")
            .detent(self.sheet)
            .modal(true)
            .label("Share photo")
            .drag_handle("Drag handle")
            .partial_height(rem(120.))
            .on_detent_change(move |detent, _, cx| {
                view.update(cx, |this, cx| {
                    this.sheet = detent;
                    cx.notify();
                })
            })
            .child(div().p(rem(24.)).child("Send to people nearby or copy a link."))
    }
}

```

## slider.rs:166

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

struct Settings {
    volume: Entity<SliderState>,
}

impl Settings {
    fn new(cx: &mut Context<Self>) -> Self {
        let volume = cx.new(|_| SliderState::new().step(5.).default_value(40.));
        Self { volume }
    }
}

impl Render for Settings {
    fn render(&mut self, _: &mut Window, _: &mut Context<Self>) -> impl IntoElement {
        MaterialSlider::new(&self.volume, "Volume")
            .size(SliderSize::Medium)
            .icon(Symbol::VOLUME_UP)
    }
}

```

## snackbar.rs:126

```rust
use gpui_kit_material::prelude::*;

let open = true; // the caller's state
let archived = Snackbar::new("archived", "Email archived")
    .open(open)
    .action("Undo", |_, _, _| println!("Undo"))
    .close("Dismiss", |_, _, _| println!("Dismissed"))
    .duration(SnackbarDuration::Short)
    .position(SnackbarPosition::Center)
    // Answer with `open(false)` on the next render.
    .on_dismiss(|_, _| println!("Time is up"));

```

## split_button.rs:36

```rust
use gpui_kit_material::prelude::*;

struct Editor {
    open: bool,
}

impl Render for Editor {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let menu = MaterialMenu::new("save-options")
            .item(MaterialMenuItem::new("Save as…"))
            .item(MaterialMenuItem::new("Export as PDF"));
        SplitButton::new("save", "Save", "More save options")
            .menu(menu)
            .open(self.open)
            .on_toggle(cx.listener(|this, open: &bool, _, cx| {
                this.open = *open;
                cx.notify();
            }))
            .on_click(|_, _window, _cx| println!("Saved"))
    }
}

```

## standard_button_group.rs:115

```rust
use gpui_kit_material::prelude::*;
use gpui_kit_material::icons::Symbol;

let playback = ButtonGroup::new("playback", "Playback")
    .button_size(ButtonSize::Medium)
    .item(IconButton::new("previous", Symbol::SKIP_PREVIOUS, "Previous"))
    .item(MaterialButton::new("play").icon(Symbol::PLAY_ARROW).child("Play"))
    .item(IconButton::new("next", Symbol::SKIP_NEXT, "Next"));

```

## stepper.rs:41

```rust
use gpui_kit_material::prelude::*;

let setup = Stepper::new("setup", "Setup progress")
    .steps(["Source", "Service", "Account"])
    .current(1)
    .state_labels("Finished", "Current", "Upcoming");

```

## tabs.rs:109

```rust
use gpui_kit_material::{icons::Symbol, prelude::*};

struct Trip {
    tab: SharedString,
}

impl Render for Trip {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        MaterialTabs::new("tabs", "Trip sections")
            .items([
                TabItem::new("flights", "Flights").icon(Symbol::FLIGHT),
                TabItem::new("hotels", "Hotels").icon(Symbol::HOTEL),
                TabItem::new("cars", "Cars").badge(NavBadge::Small),
            ])
            .selected(self.tab.clone())
            .on_change(cx.listener(|this, value: &SharedString, _, cx| {
                this.tab = value.clone();
                cx.notify();
            }))
    }
}

```

## text_field.rs:214

```rust
use gpui_kit_material::prelude::*;

struct SignIn {
    email: Entity<InputState>,
}

impl SignIn {
    fn new(window: &mut Window, cx: &mut Context<Self>) -> Self {
        let email = cx.new(|cx| InputState::new(window, cx));
        Self { email }
    }
}

impl Render for SignIn {
    fn render(&mut self, _: &mut Window, _: &mut Context<Self>) -> impl IntoElement {
        TextField::new("email", &self.email)
            .variant(TextFieldVariant::Outlined)
            .input_type(TextFieldInputType::Email)
            .label("Email")
            .supporting_text("We never share it")
            .required(true)
    }
}

```

## time_picker.rs:105

```rust
use gpui_kit_material::prelude::*;
use std::rc::Rc;

let s = SharedString::new_static;
let labels = TimePickerLabels {
    select_title: s("Select time"),
    enter_title: s("Enter time"),
    hour: s("Hour"),
    minute: s("Minute"),
    am: s("AM"),
    pm: s("PM"),
    confirm: s("OK"),
    cancel: s("Cancel"),
    switch_to_input: s("Switch to text input"),
    switch_to_dial: s("Switch to clock"),
    number: Rc::new(|n| n.to_string().into()),
    two_digits: Rc::new(|n| format!("{n:02}").into()),
    separator: s(":"),
};
assert_eq!((labels.two_digits)(7), "07");

```

## time_picker.rs:191

```rust
use gpui_kit_material::prelude::*;

struct Alarm {
    picker: Entity<TimePickerState>,
}

impl Alarm {
    fn new(window: &mut Window, cx: &mut Context<Self>) -> Self {
        let wake = Time::new(7, 30, 0, 0).unwrap();
        let picker = cx.new(|cx| {
            TimePickerState::new(time_picker_labels(), wake, window, cx)
                .format(TimeFormat::TwentyFourHour, window, cx)
                .minute_step(5)
        });
        Self { picker }
    }
}

```

## time_picker.rs:1263

```rust
use gpui_kit_material::prelude::*;

struct Alarm {
    picker: Entity<TimePickerState>,
    wake: Time,
}

impl Render for Alarm {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let view = cx.weak_entity();
        TimePicker::new("wake", &self.picker)
            .orientation(TimeOrientation::Horizontal)
            .on_confirm(move |time, _, cx| {
                let _ = view.update(cx, |this, cx| {
                    this.wake = time;
                    cx.notify();
                });
            })
    }
}

```

## toolbar.rs:460

```rust
use gpui_kit_material::{icons::Symbol, prelude::*};

struct Note {
    bold: bool,
}

impl Render for Note {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let bold = ToolbarButton::icon("bold", NavIcon::symbol(Symbol::FORMAT_BOLD), "Bold")
            .color(ToolbarColor::Vibrant)
            .toggle(true)
            .selected(self.bold)
            .on_click(cx.listener(|this, _: &ClickEvent, _, cx| {
                this.bold = !this.bold;
                cx.notify();
            }));
        let undo = ToolbarButton::icon("undo", NavIcon::symbol(Symbol::UNDO), "Undo")
            .color(ToolbarColor::Vibrant);
        Toolbar::new("format-toolbar", "Formatting")
            .color(ToolbarColor::Vibrant)
            .item(bold)
            .item(undo)
    }
}

```

## tooltip.rs:75

```rust
use gpui_kit_material::{icons::Symbol, prelude::*};
use std::time::Duration;

let favorite = MaterialTooltip::plain("favorite-tip", "Save to favorites")
    .show_delay(Duration::from_millis(300))
    .trigger(IconButton::new("favorite", Symbol::FAVORITE, "Favorite"));
// A rich tooltip with a subhead and an action; it opens below its trigger.
let present = MaterialTooltip::rich("present-tip", "Share your screen with the call.")
    .subhead("Present to everyone")
    .action(material_button("learn-more", ButtonVariant::Text).child("Learn more"))
    .trigger(MaterialButton::new("present").child("Present now"));

```

## progress/indicator.rs:44

```rust
use gpui_kit_material::prelude::*;

let loading = CircularProgress::new("loading", "Loading").wavy();
let paused = CircularProgress::new("download", "Download paused")
    .value(Some(0.8))
    .size(48.)
    .disabled(true);

```

## progress/linear.rs:78

```rust
use gpui_kit_material::prelude::*;

let upload = LinearProgress::new("upload", "Uploading files")
    .value(Some(0.62))
    .wavy();
// Thick, with the track ending where the content has loaded.
let video = LinearProgress::new("video", "Buffering video")
    .value(Some(0.3))
    .buffer(Some(0.55))
    .thick();
let waiting = LinearProgress::new("waiting", "Connecting").value(None);

```
