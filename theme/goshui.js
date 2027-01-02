// Behavior of the GoshUI components: their Alpine.js components and a fallback
// for dialogs.
//
// Load it before Alpine.js, both deferred. Alpine sets up the components it
// finds, including the ones HTMX swaps in later.
(() => {
  if (window.goshui) return;
  window.goshui = true;

  // Dialogs, in browsers without the command attribute. It needs no state, so
  // it does not depend on Alpine.
  if (!("command" in HTMLButtonElement.prototype)) {
    document.addEventListener("click", (event) => {
      const button = event.target.closest?.("button[commandfor]");
      if (!button || button.disabled) return;
      const dialog = document.getElementById(button.getAttribute("commandfor"));
      if (!(dialog instanceof HTMLDialogElement)) return;

      const command = button.getAttribute("command");
      if (command === "show-modal") {
        if (!dialog.open) dialog.showModal();
      } else if (command === "close") {
        dialog.close();
      } else {
        return;
      }
      event.preventDefault();
    });
  }

  // Returns where an arrow, Home or End key moves to in a list, or -1.
  const move = (key, index, length, previous, next) => {
    if (key === previous) return (index - 1 + length) % length;
    if (key === next) return (index + 1) % length;
    if (key === "Home") return 0;
    if (key === "End") return length - 1;
    return -1;
  };
  // Text without case or accents, for searching.
  const plain = (text) => text.normalize("NFD").replace(/\p{M}/gu, "").trim().toLowerCase();

  // Says in a region that its request failed, or takes that back.
  const fail = (region, failed) => {
    const message = region.querySelector(":scope > [data-gosh-error]");
    if (message) message.textContent = failed ? message.dataset.goshError : "";
    region.toggleAttribute("data-gosh-failed", failed);
  };
  // Asks HTMX to load a region that is still pending.
  const load = (region) => {
    if (!region?.hasAttribute("data-gosh-pending")) return;
    fail(region, false);
    region.dispatchEvent(new CustomEvent("gosh:show"));
  };
  // A region that loaded is not asked again; a failed one is.
  const loaded = (event, region) => {
    if (event.detail.elt !== region) return;
    if (event.detail.successful) region.removeAttribute("data-gosh-pending");
    else fail(region, true);
  };

  // Tabs. The selected tab is the state; panels and tabs follow it.
  const tabs = () => ({
    selected: "",
    init() {
      this.selected = this.$el.querySelector(":scope > [role=tablist] > [aria-selected=true]").id;
    },
    show(tab) {
      this.selected = tab.id;
      load(document.getElementById(tab.getAttribute("aria-controls")));
    },
    // The tabs are rendered hidden, and shown once they work.
    list: {
      ":hidden"() {
        return false;
      },
    },
    tab: {
      ":aria-selected"() {
        return String(this.selected === this.$el.id);
      },
      ":tabindex"() {
        return this.selected === this.$el.id ? 0 : -1;
      },
      "@click"(event) {
        this.show(event.currentTarget);
      },
      "@keydown"(event) {
        const all = [...event.currentTarget.parentElement.querySelectorAll(":scope > [role=tab]")];
        const to = move(event.key, all.indexOf(event.currentTarget), all.length, "ArrowLeft", "ArrowRight");
        if (to < 0) return;
        event.preventDefault();
        all[to].focus();
        this.show(all[to]);
      },
    },
    panel: {
      ":hidden"() {
        return this.selected !== this.$el.getAttribute("aria-labelledby");
      },
      "@htmx:after-request"(event) {
        loaded(event, this.$el);
      },
    },
  });

  // Menu. The browser opens and closes it as a popover.
  const menu = () => ({
    atEnd: false,
    init() {
      // The arrow keys move between the items, so Tab does not.
      for (const item of this.$el.querySelectorAll("[role=menuitem]")) item.tabIndex = -1;
    },
    trigger: {
      // Rendered hidden, and shown once the menu works.
      ":hidden"() {
        return false;
      },
      "@keydown"(event) {
        if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
        event.preventDefault();
        this.atEnd = event.key === "ArrowUp";
        event.currentTarget.click();
      },
    },
    list: {
      "@toggle"(event) {
        if (event.newState !== "open") return;
        const items = event.currentTarget.querySelectorAll("[role=menuitem]");
        items[this.atEnd ? items.length - 1 : 0]?.focus();
        this.atEnd = false;
      },
      "@click"(event) {
        if (event.target.closest("[role=menuitem]")) event.currentTarget.hidePopover();
      },
      "@keydown"(event) {
        // Tab leaves the menu from its trigger, where closing puts the focus.
        if (event.key === "Tab") {
          event.currentTarget.hidePopover();
          return;
        }
        const items = [...event.currentTarget.querySelectorAll("[role=menuitem]")];
        const index = items.indexOf(event.target);
        let to = move(event.key, index, items.length, "ArrowUp", "ArrowDown");
        if (to < 0 && event.key.length === 1 && event.key !== " ") {
          const letter = plain(event.key);
          const found = [...items.slice(index + 1), ...items.slice(0, index + 1)]
            .find((item) => plain(item.textContent).startsWith(letter));
          to = items.indexOf(found);
        }
        if (to < 0) return;
        event.preventDefault();
        items[to].focus();
      },
    },
  });

  // Combobox. The text input searches; a hidden input holds the chosen value.
  // Options are read from the DOM, since HTMX may replace them.
  const combobox = () => ({
    open: false,
    empty: false,
    active: null,
    remote: false,
    init() {
      this.remote = this.$el.hasAttribute("data-gosh-remote");
    },
    options() {
      return [...this.$refs.list.querySelectorAll("[role=option]")];
    },
    enabled() {
      return this.options().filter((o) => o.getAttribute("aria-disabled") !== "true");
    },
    activate(option) {
      for (const other of this.options()) other.setAttribute("aria-selected", String(other === option));
      this.active = option?.id ?? null;
      option?.scrollIntoView({ block: "nearest" });
    },
    close() {
      this.open = false;
      this.activate(null);
      this.announce(false);
    },
    announce(none) {
      const status = this.$refs.status;
      status.textContent = none ? status.dataset.text : "";
    },
    // Text that chose no option keeps the form from being sent.
    block(blocked) {
      const input = this.$refs.input;
      input.setCustomValidity(blocked ? input.dataset.choiceError : "");
    },
    // After the server answers, says if it found nothing.
    refresh() {
      this.activate(null);
      this.filter();
      if (document.activeElement !== this.$refs.input) return;
      this.open = true;
      this.announce(this.empty && this.$refs.input.value !== "");
    },
    // Options filtered by the server are all shown.
    filter(text = this.$refs.input.value) {
      const wanted = this.remote ? "" : plain(text);
      for (const o of this.options()) o.hidden = !plain(o.textContent).includes(wanted);
      this.empty = this.options().every((o) => o.hidden);
    },
    // After a choice the input holds its label, so every option is shown.
    reveal() {
      this.filter(this.$refs.value.value ? "" : undefined);
      this.open = true;
    },
    set(next) {
      const value = this.$refs.value;
      if (value.value === next) return;
      value.value = next;
      value.dispatchEvent(new Event("change", { bubbles: true }));
    },
    choose(option) {
      this.$refs.input.value = option.textContent.trim();
      this.block(false);
      this.set(option.dataset.value);
      this.close();
    },
    input: {
      ":aria-expanded"() {
        return String(this.open && !this.empty);
      },
      ":aria-activedescendant"() {
        return this.active;
      },
      "@input"() {
        this.set("");
        this.activate(null);
        this.filter();
        this.open = true;
        const typed = this.$refs.input.value !== "";
        this.block(typed);
        // The server has not answered yet.
        this.announce(!this.remote && typed && this.empty);
      },
      "@htmx:after-request"(event) {
        if (event.detail.successful) this.refresh();
      },
      "@click"() {
        if (!this.$refs.input.disabled) this.reveal();
      },
      "@keydown"(event) {
        if (this.$refs.input.disabled) return;
        if (event.key === "Escape") {
          if (this.open) event.preventDefault(); // Keeps a surrounding dialog open.
          this.close();
          return;
        }
        if (event.key === "Enter") {
          if (!this.open || this.empty) return;
          event.preventDefault();
          const active = this.options().find((o) => o.id === this.active);
          if (active) this.choose(active);
          return;
        }
        if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
        event.preventDefault();
        if (!this.open) this.reveal();
        const shown = this.enabled().filter((o) => !o.hidden);
        const index = shown.findIndex((o) => o.id === this.active);
        const start = index < 0 && event.key === "ArrowUp" ? 0 : index;
        this.activate(shown[move(event.key, start, shown.length, "ArrowUp", "ArrowDown")]);
      },
      // Leaving accepts a full label and drops any other text.
      "@focusout"() {
        if (!this.$refs.value.value) {
          const typed = plain(this.$refs.input.value);
          const match = this.enabled().find((o) => plain(o.textContent) === typed);
          if (match) this.choose(match);
          else this.$refs.input.value = "";
          this.block(false);
        }
        this.close();
      },
    },
    list: {
      ":hidden"() {
        return !this.open || this.empty;
      },
      // Keeps the focus in the input while an option is clicked.
      "@mousedown.prevent"() {},
      "@click"(event) {
        const option = event.target.closest("[role=option]");
        if (option && option.getAttribute("aria-disabled") !== "true") this.choose(option);
      },
      "@htmx:after-swap"() {
        this.refresh();
      },
    },
    root: {
      // A form reset does not restore hidden inputs by itself.
      "@reset.window"(event) {
        if (event.target.contains(this.$refs.value)) {
          this.$refs.value.value = this.$refs.value.dataset.default;
          this.block(false);
        }
      },
    },
  });

  // MultiCombobox: a Combobox whose choices are the tags in the list.
  const multiCombobox = () => {
    const base = combobox();
    // The tags as the server rendered them, for a form reset.
    let initial = [];
    return {
      ...base,
      init() {
        base.init.call(this);
        initial = [...this.$refs.chosen.children].map((item) => item.cloneNode(true));
        this.$nextTick(() => this.validity());
      },
      values() {
        return [...this.$refs.chosen.querySelectorAll("input")].map((input) => input.value);
      },
      // Chosen options leave the list.
      filter(text) {
        base.filter.call(this, text);
        const chosen = this.values();
        for (const o of this.options()) o.hidden ||= chosen.includes(o.dataset.value);
        this.empty = this.options().every((o) => o.hidden);
      },
      reveal() {
        this.filter();
        this.open = true;
      },
      // The tags hold the value, not a single hidden input.
      set() {},
      block() {
        this.validity();
      },
      validity() {
        const input = this.$refs.input;
        let error = input.value !== "" ? input.dataset.choiceError : "";
        if (!error && !this.values().length) error = input.dataset.requiredError ?? "";
        input.setCustomValidity(error);
      },
      changed() {
        this.validity();
        this.$refs.chosen.dispatchEvent(new CustomEvent("gosh:change", { bubbles: true }));
      },
      choose(option) {
        const { max, removeLabel } = this.$refs.chosen.parentElement.dataset;
        const value = option.dataset.value;
        const label = option.textContent.trim();
        if (this.values().includes(value)) return;
        if (Number(max) && this.values().length >= Number(max)) {
          const status = this.$refs.status;
          status.textContent = status.dataset.maxText;
          return;
        }
        const item = this.$refs.template.content.firstElementChild.cloneNode(true);
        item.querySelector("span").textContent = label;
        item.querySelector("input").value = value;
        item.querySelector("button").setAttribute("aria-label", `${removeLabel} ${label}`);
        this.$refs.chosen.append(item);
        this.$refs.input.value = "";
        this.activate(null);
        this.filter("");
        this.changed();
      },
      input: {
        ...base.input,
        "@keydown"(event) {
          const last = this.$refs.chosen.lastElementChild;
          if (event.key === "Backspace" && !this.$refs.input.value && last && !this.$refs.input.disabled) {
            last.remove();
            this.changed();
            return;
          }
          base.input["@keydown"].call(this, event);
        },
        // Text that chose nothing is dropped.
        "@focusout"() {
          this.$refs.input.value = "";
          this.validity();
          this.close();
        },
      },
      remove: {
        ":hidden"() {
          return false;
        },
        "@click"(event) {
          // The input is found before the button leaves the component.
          const input = this.$refs.input;
          event.currentTarget.closest("li").remove();
          input.focus();
          this.close();
          this.changed();
        },
      },
      root: {
        "@reset.window"(event) {
          if (!event.target.contains(this.$refs.chosen)) return;
          this.$refs.chosen.replaceChildren(...initial.map((item) => item.cloneNode(true)));
          setTimeout(() => this.validity());
        },
      },
    };
  };

  // RangeSliderField. The two inputs are the state; neither passes the other.
  // CascadeSelect without a Source. Every level is in the page; only those of
  // the chosen path are shown, and the others are disabled so as not to be sent.
  const cascade = () => {
    let form = null;
    let reset = null;
    return {
      init() {
        form = this.$el.closest("form");
        // The browser restores the values after the event.
        reset = () => setTimeout(() => this.sync());
        form?.addEventListener("reset", reset);
        this.$nextTick(() => this.sync());
      },
      destroy() {
        form?.removeEventListener("reset", reset);
      },
      sync() {
        const levels = new Map(
          [...this.$root.querySelectorAll("[data-gosh-level]")].map((level) => [level.dataset.goshLevel, level]),
        );
        const path = new Set();
        let key = "0";
        while (levels.has(key)) {
          path.add(key);
          const select = levels.get(key).querySelector("select");
          key = select.selectedOptions[0]?.dataset.goshChild;
        }
        for (const [name, level] of levels) {
          const shown = path.has(name);
          const select = level.querySelector("select");
          level.hidden = !shown;
          select.disabled = !shown;
          if (!shown) select.selectedIndex = 0;
        }
      },
      root: {
        "@change"() {
          this.sync();
        },
      },
    };
  };

  const range = () => ({
    low: "",
    high: "",
    init() {
      this.$nextTick(() => this.draw());
    },
    draw() {
      const { low, high, fill } = this.$refs;
      const min = Number(low.min);
      const max = Number(low.max);
      this.low = low.value;
      this.high = high.value;
      fill.setAttribute("x", ((low.value - min) / (max - min)) * 100);
      fill.setAttribute("width", ((high.value - low.value) / (max - min)) * 100);
      low.toggleAttribute("data-gosh-top", Number(low.value) > (min + max) / 2);
    },
    lowInput: {
      "@input"() {
        const { low, high } = this.$refs;
        if (Number(low.value) > Number(high.value)) low.value = high.value;
        this.draw();
      },
    },
    highInput: {
      "@input"() {
        const { low, high } = this.$refs;
        if (Number(high.value) < Number(low.value)) high.value = low.value;
        this.draw();
      },
    },
  });

  // AngleSliderField. The dial is a second way to move the range input.
  const angle = () => ({
    value: "",
    dragging: false,
    init() {
      this.$nextTick(() => this.turn());
    },
    turn() {
      this.value = this.$refs.input.value;
      this.$refs.needle.setAttribute("transform", `rotate(${this.value} 18 18)`);
    },
    point(event, dial) {
      const input = this.$refs.input;
      const box = dial.getBoundingClientRect();
      const x = event.clientX - (box.x + box.width / 2);
      const y = event.clientY - (box.y + box.height / 2);
      const degrees = (Math.atan2(x, -y) * 180) / Math.PI;
      const step = Number(input.step);
      let next = Math.round(((degrees + 360) % 360) / step) * step;
      if (next >= 360) next = 0;
      input.value = next;
      input.dispatchEvent(new Event("input", { bubbles: true }));
    },
    input: {
      "@input"() {
        this.turn();
      },
    },
    dial: {
      "@pointerdown"(event) {
        if (this.$refs.input.disabled || event.button !== 0) return;
        event.preventDefault();
        this.dragging = this.$refs.input.value;
        event.currentTarget.setPointerCapture(event.pointerId);
        this.$refs.input.focus();
        this.point(event, event.currentTarget);
      },
      "@pointermove"(event) {
        if (this.dragging !== false) this.point(event, event.currentTarget);
      },
      "@lostpointercapture"() {
        if (this.dragging !== false && this.dragging !== this.$refs.input.value) {
          this.$refs.input.dispatchEvent(new Event("change", { bubbles: true }));
        }
        this.dragging = false;
      },
    },
  });

  // InputField with Strength: a hint from the length and the kinds of character.
  const strength = () => ({
    used: false,
    init() {
      this.$nextTick(() => this.measure());
    },
    score(text) {
      if (!text) return 0;
      if (text.length < 8 || new Set(text).size < 5) return 1;
      const kinds = [/\p{Ll}/u, /\p{Lu}/u, /\p{N}/u, /[^\p{L}\p{N}]/u].filter((kind) => kind.test(text)).length;
      return Math.min(4, 1 + (text.length >= 12) + (text.length >= 16) + (kinds >= 3) + (kinds === 4 && text.length >= 12));
    },
    measure() {
      const score = this.score(this.$root.querySelector("input").value);
      const { meter, level } = this.$refs;
      this.used = score > 0;
      meter.value = score;
      const text = score ? level.getAttribute(`data-levels-${score}`) : "";
      if (level.textContent !== text) level.textContent = text;
    },
    root: {
      "@input"() {
        this.measure();
      },
      "@reset.window"(event) {
        if (event.target.contains(this.$root)) setTimeout(() => this.measure());
      },
    },
    result: {
      ":hidden"() {
        return !this.used;
      },
    },
  });

  // Tooltip. CSS shows it; Escape hides it until the pointer or focus leaves.
  const tooltip = () => ({
    dismissed: false,
    root: {
      ":data-dismissed"() {
        return this.dismissed ? "" : null;
      },
      "@keydown.escape.window"() {
        this.dismissed = this.$root.matches(":hover, :focus-within");
      },
      "@mouseleave"() {
        this.dismissed = false;
      },
      "@focusout"() {
        this.dismissed = false;
      },
    },
  });

  // Dialog, Popover and Disclosure with a Source: load it when first opened.
  const lazy = () => ({
    observer: null,
    init() {
      const root = this.$el;
      const show = () => load(root.querySelector(":scope > [data-gosh-pending]"));
      // Popovers and details fire toggle; a dialog gets the open attribute.
      root.addEventListener("toggle", (event) => {
        if (event.target === root && (event.newState === "open" || root.open)) show();
      });
      this.observer = new MutationObserver(() => root.open && show());
      this.observer.observe(root, { attributeFilter: ["open"] });
    },
    destroy() {
      this.observer.disconnect();
    },
    region: {
      "@htmx:after-request"(event) {
        loaded(event, this.$el);
      },
    },
  });

  const focusable = 'a[href], button:not(:disabled), input:not(:disabled), select:not(:disabled), ' +
    'textarea:not(:disabled), summary, [tabindex]:not([tabindex="-1"])';
  // Moves the focus out of an element about to be removed, if it was inside, so
  // that it is not lost to the body.
  const leave = (root) => {
    if (root.contains(document.activeElement)) {
      // A modal dialog keeps the focus inside it.
      const scope = root.closest("dialog, [popover]") ?? document;
      const others = [...scope.querySelectorAll(focusable)]
        .filter((el) => !root.contains(el) && el.getClientRects().length > 0);
      const next = others.find((el) => root.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING);
      (next ?? others.at(-1))?.focus();
    }
  };
  const remove = (root) => {
    leave(root);
    root.remove();
  };

  // Alert, Toast and Tag. Removes itself on request, or after data-duration.
  const dismiss = () => ({
    timer: 0,
    init() {
      const root = this.$el;
      const duration = Number(root.dataset.duration);
      if (!duration) return;
      const expire = () => {
        // Waits while the pointer or the focus is on it.
        if (root.matches(":hover, :focus-within")) this.timer = setTimeout(expire, duration);
        else root.remove();
      };
      this.timer = setTimeout(expire, duration);
    },
    destroy() {
      clearTimeout(this.timer);
    },
    close: {
      // The button is rendered hidden, and shown once it works.
      ":hidden"() {
        return false;
      },
      "@click"() {
        remove(this.$root);
      },
    },
    // A Tag that the server removes, by answering over it.
    server: {
      "@htmx:before-swap"(event) {
        if (event.detail.shouldSwap) leave(this.$root);
      },
    },
  });

  // LineChart and AreaChart. What was chosen in a chart is kept by its id, so
  // that it survives the chart being replaced.
  const charts = new Map();
  const chart = () => ({
    off: [],
    init() {
      const root = this.$el;
      const state = charts.get(root.id) ?? { off: [], open: false };
      charts.set(root.id, state);
      this.off = state.off;
      const data = root.querySelector("details");
      data.open = state.open;
      data.addEventListener("toggle", () => (state.open = data.open));
      // The answer of a Source may have no Alpine component, and the buttons of
      // the legend are still hidden when HTMX gives the focus back.
      root.addEventListener("htmx:beforeSwap", (event) => {
        if (!event.detail.shouldSwap) return;
        const focused = root.contains(document.activeElement) ? document.activeElement.id : "";
        const open = data.open;
        document.addEventListener("htmx:afterSettle", () => {
          const next = document.getElementById(root.id);
          if (!next) return;
          next.querySelector("details").open = open;
          if (focused && document.activeElement === document.body) document.getElementById(focused)?.focus();
        }, { once: true });
      });
      for (const line of root.querySelectorAll("g[data-gosh-series]")) {
        line.toggleAttribute("data-gosh-off", this.off.includes(line.dataset.goshName));
      }
    },
    // The name shows without Alpine; the button replaces it.
    name: {
      ":hidden"() {
        return true;
      },
    },
    key: {
      ":hidden"() {
        return false;
      },
      ":aria-pressed"() {
        return String(!this.off.includes(this.$el.dataset.goshName));
      },
      "@click"() {
        const { goshName, goshSeries } = this.$el.dataset;
        const state = charts.get(this.$root.id);
        const hide = !state.off.includes(goshName);
        state.off = hide ? [...state.off, goshName] : state.off.filter((other) => other !== goshName);
        this.off = state.off;
        this.$root.querySelector(`g[data-gosh-series="${goshSeries}"]`).toggleAttribute("data-gosh-off", hide);
      },
    },
  });

  // Password with Reveal.
  const reveal = () => ({
    shown: false,
    input: {
      ":type"() {
        return this.shown ? "text" : "password";
      },
    },
    toggle: {
      ":hidden"() {
        return false;
      },
      ":aria-pressed"() {
        return String(this.shown);
      },
      "@click"() {
        this.shown = !this.shown;
      },
    },
  });

  // Textarea with MaxLength.
  const counter = () => ({
    length: 0,
    init() {
      this.length = this.$el.querySelector("textarea").value.length;
    },
    input: {
      "@input"(event) {
        this.length = event.target.value.length;
      },
    },
  });

  // File input with MaxSize. The custom validity stops the form from sending.
  const file = () => ({
    error: "",
    input: {
      "@change"(event) {
        const input = event.target;
        const large = [...input.files].some((f) => f.size > Number(input.dataset.maxSize));
        this.error = large ? input.dataset.sizeError : "";
        input.setCustomValidity(this.error);
        if (large) input.setAttribute("aria-invalid", "true");
        else input.removeAttribute("aria-invalid");
      },
    },
  });

  // Avatar: initials when the picture fails to load.
  const avatar = () => ({
    failed: false,
    init() {
      // The error may have happened before Alpine started.
      const image = this.$el.querySelector("img");
      this.failed = image.complete && image.naturalWidth === 0;
    },
    image: {
      ":hidden"() {
        return this.failed;
      },
      "@error"() {
        this.failed = true;
      },
    },
    fallback: {
      ":hidden"() {
        return !this.failed;
      },
    },
  });

  // Image with a Fallback: swaps the picture once if it cannot be shown.
  const image = () => ({
    used: false,
    init() {
      // The error may have happened before Alpine started.
      const img = this.$el;
      if (img.complete && img.naturalWidth === 0) img.decode().catch(() => this.fallback(img));
    },
    fallback(img) {
      if (this.used) return;
      this.used = true;
      img.src = img.dataset.fallback;
    },
    image: {
      "@error"(event) {
        this.fallback(event.target);
      },
    },
  });

  // Changes an input from code, so that HTMX and other listeners notice.
  const notify = (input) => {
    input.dispatchEvent(new Event("input", { bubbles: true }));
    input.dispatchEvent(new Event("change", { bubbles: true }));
  };

  // NumberField. The input applies its own limits and step.
  const stepper = () => {
    const button = (method) => ({
      ":hidden"() {
        return false;
      },
      "@click"() {
        const input = this.$refs.input;
        const before = input.value;
        input[method]();
        if (input.value !== before) notify(input);
      },
    });
    return { decrease: button("stepDown"), increase: button("stepUp") };
  };

  // SliderField.
  const slider = () => ({
    value: "",
    init() {
      this.value = this.$el.querySelector("input").value;
    },
    input: {
      "@input"(event) {
        this.value = event.target.value;
      },
    },
  });

  // TagsField. The list in the DOM is the state.
  const tags = () => ({
    values() {
      return [...this.$refs.list.querySelectorAll("input")].map((input) => input.value);
    },
    changed() {
      this.$root.dispatchEvent(new CustomEvent("gosh:change"));
    },
    add(input) {
      const value = input.value.trim();
      const max = Number(this.$root.dataset.max);
      if (!value || (max && this.values().length >= max)) return;
      input.value = "";
      if (this.values().some((other) => plain(other) === plain(value))) return;
      const item = this.$refs.template.content.firstElementChild.cloneNode(true);
      item.querySelector("span").textContent = value;
      item.querySelector("input").value = value;
      item.querySelector("button").setAttribute("aria-label", `${this.$root.dataset.removeLabel} ${value}`);
      this.$refs.list.append(item);
      this.changed();
    },
    input: {
      "@keydown"(event) {
        const input = event.target;
        if (event.isComposing) return;
        // Enter on an empty input still submits the form.
        if (event.key === "," || (event.key === "Enter" && input.value.trim())) {
          event.preventDefault();
          this.add(input);
        } else if (event.key === "Backspace" && !input.value && this.$refs.list.lastElementChild) {
          this.$refs.list.lastElementChild.remove();
          this.changed();
        }
      },
      // Text left behind is not lost.
      "@focusout"(event) {
        this.add(event.target);
      },
    },
    remove: {
      ":hidden"() {
        return false;
      },
      "@click"(event) {
        // $root cannot be found from an element that was removed.
        const root = this.$root;
        event.currentTarget.closest("li").remove();
        root.querySelector("input:not([type=hidden])").focus();
        root.dispatchEvent(new CustomEvent("gosh:change"));
      },
    },
  });

  // CopyButton.
  const copy = () => ({
    text: "",
    timer: 0,
    init() {
      this.text = this.$el.dataset.label;
    },
    destroy() {
      clearTimeout(this.timer);
    },
    async write() {
      const data = this.$root.dataset;
      try {
        await navigator.clipboard.writeText(data.text);
        this.text = data.copied;
      } catch {
        this.text = data.failed;
      }
      clearTimeout(this.timer);
      this.timer = setTimeout(() => (this.text = data.label), 2000);
    },
    button: {
      ":hidden"() {
        return false;
      },
      "@click"() {
        this.write();
      },
    },
  });

  // PinInput with AutoSubmit: sends the form once the code is complete.
  const pin = () => ({
    input: {
      "@input"(event) {
        const input = event.target;
        if (input.value.length === input.maxLength && input.validity.valid) input.form?.requestSubmit();
      },
    },
  });

  // EditableForm: Escape cancels, as the Cancel button does.
  const editable = () => ({
    form: {
      // Prevented, so that a surrounding dialog stays open.
      "@keydown.escape.prevent"() {
        this.$refs.cancel.click();
      },
    },
  });

  // CheckboxGroup and CheckboxCards, with Max or SelectAll.
  const checks = () => ({
    max: 0,
    init() {
      this.max = Number(this.$el.dataset.max ?? 0);
      this.sync();
    },
    boxes() {
      return [...this.$root.querySelectorAll("input[type=checkbox][name]")];
    },
    // Applies the limit and shows in the SelectAll box how many are checked.
    sync() {
      const boxes = this.boxes();
      const checked = boxes.filter((box) => box.checked).length;
      if (this.max) {
        for (const box of boxes) {
          if (!box.hasAttribute("data-gosh-disabled")) box.disabled = !box.checked && checked >= this.max;
        }
      }
      const all = this.$root.querySelector("[x-ref=all]");
      if (!all) return;
      // Disabled boxes cannot be changed, so they do not count.
      const open = boxes.filter((box) => !box.disabled);
      const marked = open.filter((box) => box.checked).length;
      all.checked = open.length > 0 && marked === open.length;
      all.indeterminate = marked > 0 && marked < open.length;
    },
    group: {
      "@change"() {
        this.sync();
      },
    },
    allRow: {
      ":hidden"() {
        return false;
      },
    },
    all: {
      // Runs before the change reaches the fieldset, where HTMX reads it.
      "@change"(event) {
        for (const box of this.boxes()) {
          if (!box.disabled) box.checked = event.target.checked;
        }
      },
    },
  });

  // Calendar: the up and down arrows move by a week. Left and right are native.
  const calendar = () => ({
    grid: {
      "@keydown"(event) {
        const step = { ArrowUp: -7, ArrowDown: 7 }[event.key];
        if (!step || event.target.type !== "radio") return;
        event.preventDefault();
        const days = [...this.$root.querySelectorAll("input[type=radio]")];
        const to = days[days.indexOf(event.target) + step];
        if (!to || to.disabled) return;
        to.focus();
        to.click();
      },
    },
  });

  // DatePicker with CalendarURL: copies the day chosen in the popover.
  const datePicker = () => ({
    commit(day) {
      const input = this.$refs.input;
      input.value = day.value;
      input.dispatchEvent(new Event("change", { bubbles: true }));
      day.closest("[popover]").hidePopover();
      input.focus();
    },
    // Marks the day of the input in a calendar that just arrived.
    mark() {
      for (const day of this.$root.querySelectorAll("[popover] input[type=radio]")) {
        if (day.value === this.$refs.input.value) day.checked = true;
      }
    },
    trigger: {
      ":hidden"() {
        return false;
      },
    },
    root: {
      "@click"(event) {
        // The arrow keys also click, with no detail; they only move.
        if (event.detail > 0 && event.target.matches("[popover] input[type=radio]")) this.commit(event.target);
      },
      "@keydown.enter"(event) {
        if (!event.target.matches("[popover] input[type=radio]")) return;
        event.preventDefault();
        this.commit(event.target);
      },
      "@htmx:after-settle"() {
        this.mark();
      },
    },
  });

  // Listbox with CountLabel.
  const selected = () => ({
    chosen: 0,
    init() {
      this.chosen = this.$el.querySelector("select").selectedOptions.length;
    },
    input: {
      "@change"(event) {
        this.chosen = event.target.selectedOptions.length;
      },
    },
    count: {
      ":hidden"() {
        return false;
      },
    },
  });

  // TreeView: the arrow keys. Enter, Space and Tab are native.
  const tree = () => ({
    tree: {
      "@keydown"(event) {
        const item = event.target.closest(".gosh-tree-item");
        if (!item) return;
        const branch = item.matches("summary") ? item.parentElement : null;
        const items = [...this.$root.querySelectorAll("summary, a.gosh-tree-item")]
          .filter((el) => el.getClientRects().length > 0);
        let to = null;
        if (event.key === "ArrowRight" && branch && !branch.open) branch.open = true;
        else if (event.key === "ArrowLeft" && branch?.open) branch.open = false;
        else if (event.key === "ArrowLeft") to = (branch ?? item).parentElement.closest("details")?.querySelector(":scope > summary");
        else {
          const index = move(event.key, items.indexOf(item), items.length, "ArrowUp", "ArrowDown");
          if (index < 0) return;
          to = items[index];
        }
        event.preventDefault();
        to?.focus();
      },
    },
  });

  // ActionBar: counts the checked boxes with its name.
  const actionBar = () => ({
    count: 0,
    announcement: "",
    observer: null,
    init() {
      this.recount();
      // Boxes may arrive or leave with a swap.
      this.observer = new MutationObserver((records) => {
        if (records.some((r) => !this.$root.contains(r.target))) this.recount();
      });
      this.observer.observe(document.body, { childList: true, subtree: true });
      this.change = () => queueMicrotask(() => this.recount());
      document.addEventListener("change", this.change);
    },
    destroy() {
      this.observer.disconnect();
      document.removeEventListener("change", this.change);
    },
    boxes() {
      return [...document.getElementsByName(this.$root.dataset.name)].filter((box) => box.type === "checkbox");
    },
    recount() {
      const count = this.boxes().filter((box) => box.checked).length;
      if (count === this.count) return;
      this.count = count;
      const label = this.$root.querySelector("[x-bind=counted]").lastChild.textContent.trim();
      this.announcement = `${count} ${label}`;
    },
    bar: {
      ":hidden"() {
        return this.count === 0;
      },
    },
    counted: {
      ":hidden"() {
        return false;
      },
    },
    clear: {
      ":hidden"() {
        return false;
      },
      "@click"() {
        const boxes = this.boxes();
        for (const box of boxes) box.checked = false;
        // The focus is on the bar, which is about to hide.
        boxes[0]?.focus();
        boxes[0]?.dispatchEvent(new Event("change", { bubbles: true }));
      },
    },
  });

  // Carousel: buttons that scroll by one slide.
  const carousel = () => ({
    first: true,
    last: false,
    // The slide the buttons are scrolling to, so that a second click during the
    // animation goes one further.
    target: null,
    init() {
      const slides = this.$refs.slides;
      this.update = () => {
        // Negative when lines go from right to left.
        const at = Math.abs(slides.scrollLeft);
        this.first = at <= 1;
        this.last = at + slides.clientWidth >= slides.scrollWidth - 1;
        if (this.target !== null && Math.abs(at - this.target * slides.clientWidth) <= 1) this.target = null;
      };
      this.release = () => (this.target = null);
      slides.addEventListener("scroll", this.update, { passive: true });
      for (const name of ["pointerdown", "wheel", "keydown"]) {
        slides.addEventListener(name, this.release, { passive: true });
      }
      this.observer = new ResizeObserver(this.update);
      this.observer.observe(slides);
    },
    destroy() {
      this.observer.disconnect();
    },
    go(step) {
      const slides = this.$refs.slides;
      const width = slides.clientWidth;
      const from = this.target ?? Math.round(Math.abs(slides.scrollLeft) / width);
      this.target = Math.min(slides.children.length - 1, Math.max(0, from + step));
      const side = getComputedStyle(slides).direction === "rtl" ? -1 : 1;
      slides.scrollTo({ left: side * this.target * width });
    },
    controls: {
      ":hidden"() {
        return false;
      },
    },
    // Not disabled, which would drop the focus at either end.
    previous: {
      ":aria-disabled"() {
        return String(this.first);
      },
      "@click"() {
        this.go(-1);
      },
    },
    next: {
      ":aria-disabled"() {
        return String(this.last);
      },
      "@click"() {
        this.go(1);
      },
    },
  });

  // Splitter. The size is set through CSSOM, which the strict policy allows.
  const splitter = () => ({
    size: 50,
    saved: 50,
    init() {
      this.size = this.saved = Number(this.$el.dataset.size);
      this.apply();
    },
    apply() {
      this.$refs.start.style.setProperty("--gosh-split", `${this.size}%`);
    },
    resize(size) {
      this.size = Math.min(90, Math.max(10, Math.round(size)));
      this.apply();
    },
    save() {
      const value = this.$refs.value;
      if (this.size === this.saved) return;
      this.saved = this.size;
      if (!value) return;
      value.value = this.size;
      value.dispatchEvent(new Event("change", { bubbles: true }));
    },
    handle: {
      ":hidden"() {
        return false;
      },
      ":aria-valuenow"() {
        return this.size;
      },
      "@keydown"(event) {
        const rtl = getComputedStyle(this.$root).direction === "rtl";
        const step = { ArrowLeft: rtl ? 5 : -5, ArrowRight: rtl ? -5 : 5, Home: -100, End: 100 }[event.key];
        if (!step) return;
        event.preventDefault();
        this.resize(this.size + step);
        this.save();
      },
      "@pointerdown"(event) {
        event.preventDefault();
        event.target.setPointerCapture(event.pointerId);
        event.target.focus();
      },
      "@pointermove"(event) {
        if (!event.target.hasPointerCapture(event.pointerId)) return;
        const box = this.$root.getBoundingClientRect();
        const share = ((event.clientX - box.left) / box.width) * 100;
        this.resize(getComputedStyle(this.$root).direction === "rtl" ? 100 - share : share);
      },
      "@lostpointercapture"() {
        this.save();
      },
    },
  });

  // FileField with Dropzone: marks the area while files are over it. The native
  // input takes the drop.
  const drop = () => ({
    depth: 0,
    zone: {
      ":data-over"() {
        return this.depth > 0 ? "" : null;
      },
      "@dragenter"() {
        this.depth++;
      },
      "@dragleave"() {
        this.depth--;
      },
      "@drop"() {
        this.depth = 0;
      },
    },
  });

  // ColorModeButton. The mode of <html> is the state; a cookie lets the server
  // render it on the next page.
  const modes = ["light", "dark", "system"];
  const colorMode = () => ({
    mode: "light",
    init() {
      this.mode = document.documentElement.dataset.theme || this.$el.dataset.mode;
    },
    button: {
      ":hidden"() {
        return false;
      },
      "x-text"() {
        return this.$root.dataset[this.mode];
      },
      "@click"() {
        const next = modes[(modes.indexOf(this.mode) + 1) % modes.length];
        const secure = location.protocol === "https:" ? "; Secure" : "";
        document.documentElement.dataset.theme = next;
        document.cookie = `gosh-theme=${next}; Path=/; Max-Age=31536000; SameSite=Lax${secure}`;
        window.dispatchEvent(new CustomEvent("gosh:color-mode", { detail: next }));
      },
      // Every button of the page follows.
      "@gosh:color-mode.window"(event) {
        this.mode = event.detail;
      },
    },
  });

  // ColorPicker. The input is the state; its text and swatches follow it.
  const color = () => ({
    value: "",
    init() {
      this.value = this.$el.querySelector("input").value;
    },
    input: {
      "@input"(event) {
        this.value = event.target.value;
      },
      "@change"(event) {
        this.value = event.target.value;
      },
    },
    text: {
      ":hidden"() {
        return false;
      },
      "x-text"() {
        return this.value;
      },
    },
    list: {
      ":hidden"() {
        return false;
      },
    },
    swatch: {
      ":aria-pressed"() {
        return String(this.value === this.$el.dataset.color.toLowerCase());
      },
      "@click"(event) {
        const input = this.$root.querySelector("input[type=color]");
        if (input.disabled) return;
        input.value = event.currentTarget.dataset.color.toLowerCase();
        notify(input);
      },
    },
  });

  // SignaturePad. Each stroke adds to the path, which is what the form sends.
  const signature = () => ({
    drawing: false,
    // Stays below the limit that ValidateSignature accepts.
    limit: 99000,
    point(event) {
      const svg = event.currentTarget;
      const at = new DOMPoint(event.clientX, event.clientY).matrixTransform(svg.getScreenCTM().inverse());
      const within = (n, max) => Math.round(Math.min(max, Math.max(0, n)));
      return `${within(at.x, svg.viewBox.baseVal.width)} ${within(at.y, svg.viewBox.baseVal.height)}`;
    },
    extend(command) {
      const path = this.$refs.path;
      const d = path.getAttribute("d") ?? "";
      if (d.length < this.limit) path.setAttribute("d", d + command);
    },
    finish() {
      if (!this.drawing) return;
      this.drawing = false;
      this.$refs.value.value = this.$refs.path.getAttribute("d");
      this.$refs.value.dispatchEvent(new Event("change", { bubbles: true }));
    },
    erase() {
      this.$refs.path.setAttribute("d", "");
      this.$refs.value.value = "";
    },
    pad: {
      "@pointerdown"(event) {
        const svg = event.currentTarget;
        if (event.button !== 0 || svg.hasAttribute("data-disabled")) return;
        event.preventDefault();
        svg.setPointerCapture(event.pointerId);
        this.drawing = true;
        // The second point makes a single tap visible.
        const at = this.point(event);
        this.extend(`M${at}L${at}`);
      },
      "@pointermove"(event) {
        if (this.drawing) this.extend(`L${this.point(event)}`);
      },
      "@lostpointercapture"() {
        this.finish();
      },
    },
    clear: {
      ":hidden"() {
        return false;
      },
      "@click"() {
        this.erase();
        this.$refs.value.dispatchEvent(new Event("change", { bubbles: true }));
      },
    },
    root: {
      // A form reset does not restore hidden inputs by itself.
      "@reset.window"(event) {
        if (!event.target.contains(this.$refs.value)) return;
        const saved = this.$refs.value.dataset.default;
        this.$refs.value.value = saved;
        this.$refs.path.setAttribute("d", saved);
      },
    },
  });

  // Timer. Time is measured against the clock, so that a slow tab does not drift.
  const timer = () => ({
    interval: 0,
    // Milliseconds counted before the last start.
    counted: 0,
    since: 0,
    done: false,
    init() {
      if (this.$el.hasAttribute("data-autostart")) this.start();
    },
    destroy() {
      clearInterval(this.interval);
    },
    elapsed() {
      return this.counted + (this.interval ? Date.now() - this.since : 0);
    },
    show() {
      const { seconds, up } = this.$root.dataset;
      const passed = Math.floor(this.elapsed() / 1000);
      const total = up !== undefined ? Number(seconds) + passed : Math.max(0, Number(seconds) - passed);
      const two = (n) => String(n).padStart(2, "0");
      const hours = Math.floor(total / 3600);
      const text = `${two(Math.floor(total / 60) % 60)}:${two(total % 60)}`;
      this.$root.querySelector("[x-ref=value]").textContent = hours ? `${hours}:${text}` : text;
      if (up === undefined && total === 0 && this.interval) this.finish();
    },
    start() {
      if (this.done) this.reset();
      this.since = Date.now();
      this.interval = setInterval(() => this.show(), 250);
      this.label();
    },
    stop() {
      this.counted = this.elapsed();
      clearInterval(this.interval);
      this.interval = 0;
      this.label();
    },
    finish() {
      this.stop();
      this.done = true;
      this.$root.querySelector("[x-ref=status]").textContent = this.$root.dataset.done;
      load(this.$root.querySelector(":scope > [data-gosh-pending]"));
    },
    reset() {
      this.stop();
      this.counted = 0;
      this.done = false;
      this.$root.querySelector("[x-ref=status]").textContent = "";
      this.show();
    },
    label() {
      const data = this.$root.dataset;
      this.$root.querySelector("[x-bind=toggleButton]").textContent = this.interval ? data.pause : data.start;
    },
    controls: {
      ":hidden"() {
        return false;
      },
    },
    toggleButton: {
      "@click"() {
        if (this.interval) this.stop();
        else this.start();
      },
    },
    resetButton: {
      "@click"() {
        this.reset();
      },
    },
  });

  // Tour. The popover is opened by the browser; this moves between its steps.
  const tour = () => ({
    at: 0,
    steps() {
      return [...this.$root.querySelectorAll("[data-gosh-step]")];
    },
    // Removes the outline from the element of the last step.
    unmark() {
      for (const el of document.querySelectorAll("[data-gosh-spotlight]")) el.removeAttribute("data-gosh-spotlight");
    },
    show(at) {
      const steps = this.steps();
      this.at = at;
      steps.forEach((step, i) => (step.hidden = i !== at));
      this.$root.querySelector("[x-ref=count]").textContent = `${at + 1} / ${steps.length}`;
      this.$root.querySelector("[x-bind=back]").setAttribute("aria-disabled", String(at === 0));
      const next = this.$root.querySelector("[x-bind=next]");
      next.textContent = at === steps.length - 1 ? next.dataset.done : next.dataset.next;
      this.unmark();
      const target = document.getElementById(steps[at].dataset.goshStep);
      target?.setAttribute("data-gosh-spotlight", "");
      target?.scrollIntoView({ block: "center" });
    },
    destroy() {
      this.unmark();
    },
    panel: {
      "@toggle"(event) {
        if (event.newState === "open") this.show(0);
        else this.unmark();
      },
    },
    controls: {
      ":hidden"() {
        return false;
      },
    },
    back: {
      "@click"() {
        if (this.at > 0) this.show(this.at - 1);
      },
    },
    next: {
      "@click"() {
        if (this.at < this.steps().length - 1) this.show(this.at + 1);
        else this.$root.hidePopover();
      },
    },
  });

  // FloatingPanel. Moved through CSSOM, which the strict policy allows.
  const floating = () => ({
    grab: null,
    move(left, top) {
      const panel = this.$root;
      const within = (n, max) => Math.round(Math.min(Math.max(0, max), Math.max(0, n)));
      const page = document.documentElement;
      panel.style.inset = "auto";
      panel.style.left = `${within(left, page.clientWidth - panel.offsetWidth)}px`;
      panel.style.top = `${within(top, page.clientHeight - panel.offsetHeight)}px`;
    },
    panel: {
      "@keydown.escape"() {
        this.$root.hidePopover();
      },
    },
    handle: {
      ":hidden"() {
        return false;
      },
      "@keydown"(event) {
        const step = { ArrowLeft: [-20, 0], ArrowRight: [20, 0], ArrowUp: [0, -20], ArrowDown: [0, 20] }[event.key];
        if (!step) return;
        event.preventDefault();
        const box = this.$root.getBoundingClientRect();
        this.move(box.left + step[0], box.top + step[1]);
      },
      "@pointerdown"(event) {
        event.preventDefault();
        event.currentTarget.setPointerCapture(event.pointerId);
        event.currentTarget.focus();
        const box = this.$root.getBoundingClientRect();
        this.grab = [event.clientX - box.left, event.clientY - box.top];
      },
      "@pointermove"(event) {
        if (this.grab) this.move(event.clientX - this.grab[0], event.clientY - this.grab[1]);
      },
      "@lostpointercapture"() {
        this.grab = null;
      },
    },
  });

  document.addEventListener("alpine:init", () => {
    window.Alpine.data("goshTour", tour);
    window.Alpine.data("goshFloating", floating);
    window.Alpine.data("goshDrop", drop);
    window.Alpine.data("goshColorMode", colorMode);
    window.Alpine.data("goshColor", color);
    window.Alpine.data("goshSignature", signature);
    window.Alpine.data("goshTimer", timer);
    window.Alpine.data("goshCalendar", calendar);
    window.Alpine.data("goshDatePicker", datePicker);
    window.Alpine.data("goshSelected", selected);
    window.Alpine.data("goshTree", tree);
    window.Alpine.data("goshActionBar", actionBar);
    window.Alpine.data("goshCarousel", carousel);
    window.Alpine.data("goshSplitter", splitter);
    window.Alpine.data("goshChecks", checks);
    window.Alpine.data("goshChart", chart);
    window.Alpine.data("goshMultiCombobox", multiCombobox);
    window.Alpine.data("goshRange", range);
    window.Alpine.data("goshCascade", cascade);
    window.Alpine.data("goshAngle", angle);
    window.Alpine.data("goshStrength", strength);
    window.Alpine.data("goshImage", image);
    window.Alpine.data("goshPin", pin);
    window.Alpine.data("goshEditable", editable);
    window.Alpine.data("goshStepper", stepper);
    window.Alpine.data("goshSlider", slider);
    window.Alpine.data("goshTags", tags);
    window.Alpine.data("goshCopy", copy);
    window.Alpine.data("goshTabs", tabs);
    window.Alpine.data("goshMenu", menu);
    window.Alpine.data("goshCombobox", combobox);
    window.Alpine.data("goshTooltip", tooltip);
    window.Alpine.data("goshLazy", lazy);
    window.Alpine.data("goshDismiss", dismiss);
    window.Alpine.data("goshReveal", reveal);
    window.Alpine.data("goshCounter", counter);
    window.Alpine.data("goshFile", file);
    window.Alpine.data("goshAvatar", avatar);
  });
})();
