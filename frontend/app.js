"use strict";

const api = window.go.main.App;
const ALL_SUPPLIERS = "Все поставщики";
const ICONS = { info: "i", warning: "!", error: "×", question: "?" };

const state = {
  user: null,
  lookups: null,
  query: { search: "", supplier: ALL_SUPPLIERS, sort: "" },
  products: [],
  selectedArticle: null,
  orders: [],
  selectedOrderId: null,
};

const $ = (selector) => document.querySelector(selector);
const view = $("#view");

function esc(text) {
  const div = document.createElement("div");
  div.textContent = text ?? "";
  return div.innerHTML.replaceAll('"', "&quot;");
}

const money = (kopecks) =>
  (kopecks / 100).toLocaleString("ru-RU", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

const isAdmin = () => state.user?.role === "Администратор";
const canSearch = () => isAdmin() || state.user?.role === "Менеджер";

// showDialog shows a message window with a title and an icon and resolves
// to true if the user pressed the first button.
function showDialog(kind, title, text, buttons) {
  return new Promise((resolve) => {
    const modal = $("#modal");
    modal.innerHTML = `
      <div class="dialog" role="alertdialog">
        <div class="dialog-title">${esc(title)}</div>
        <div class="dialog-body">
          <div class="dialog-icon ${kind}">${ICONS[kind]}</div>
          <div>${esc(text)}</div>
        </div>
        <div class="dialog-buttons">
          ${buttons.map((label, i) => `<button data-answer="${i === 0}">${esc(label)}</button>`).join("")}
        </div>
      </div>`;
    modal.hidden = false;
    modal.querySelectorAll("button").forEach((button) =>
      button.addEventListener("click", () => {
        modal.hidden = true;
        resolve(button.dataset.answer === "true");
      }));
    modal.querySelector("button").focus();
  });
}

const inform = (title, text) => showDialog("info", title, text, ["OK"]);
const warn = (title, text) => showDialog("warning", title, text, ["OK"]);
const confirmAction = (title, text) => showDialog("question", title, text, ["Да", "Нет"]);

// call runs an interface method. A mistake of the user is shown as a
// warning, any other failure as an error. It returns the result or null.
async function call(title, method, ...args) {
  try {
    const result = await api[method](...args);
    if (result && result.problem) {
      await warn(title, result.problem);
      return null;
    }
    return result ?? {};
  } catch (error) {
    await showDialog("error", "Ошибка", String(error), ["OK"]);
    return null;
  }
}

function setPage(title, { back = null, logout = false } = {}) {
  window.runtime.WindowSetTitle(title);
  $("#header").hidden = false;
  $("#page-title").textContent = title;
  $("#user-name").textContent = state.user?.fullName ?? "Гость";
  const backButton = $("#back-button");
  backButton.hidden = !back;
  backButton.onclick = back;
  const logoutButton = $("#logout-button");
  logoutButton.hidden = !logout;
  logoutButton.onclick = logoutUser;
}

async function logoutUser() {
  await api.Logout();
  state.user = null;
  showLogin();
}

// ---- Login ----

function showLogin() {
  window.runtime.WindowSetTitle("Вход");
  $("#header").hidden = true;
  view.innerHTML = `
    <form class="login" id="login-form">
      <img class="logo" src="/photos/icon.png" alt="Логотип">
      <h2>Обувь</h2>
      <input id="login" placeholder="Логин" autocomplete="username" autofocus>
      <input id="password" type="password" placeholder="Пароль" autocomplete="current-password">
      <button type="submit">Войти</button>
      <button type="button" id="guest">Войти как гость</button>
    </form>`;
  $("#login-form").onsubmit = async (event) => {
    event.preventDefault();
    const login = $("#login").value.trim();
    const password = $("#password").value;
    if (!login || !password) {
      await inform("Не все поля заполнены", "Введите логин и пароль или нажмите «Войти как гость».");
      return;
    }
    const result = await call("Вход не выполнен", "Login", login, password);
    if (result) openProducts(result.user);
  };
  $("#guest").onclick = async () => {
    await api.LoginAsGuest();
    openProducts(null);
  };
}

async function openProducts(user) {
  state.user = user;
  state.query = { search: "", supplier: ALL_SUPPLIERS, sort: "" };
  state.selectedArticle = null;
  state.lookups = state.lookups ?? (await call("Ошибка", "Lookups"));
  if (!state.lookups) return showLogin();
  showProducts();
}

// ---- Product list ----

async function showProducts() {
  setPage("Список товаров", { logout: true });
  const suppliers = [ALL_SUPPLIERS, ...state.lookups.suppliers.map((s) => s.title)];
  view.innerHTML = `
    ${canSearch() ? `
    <div class="tools">
      <label>Поиск: <input type="search" id="search" value="${esc(state.query.search)}"></label>
      <select id="sort">
        <option value="">Без сортировки</option>
        <option value="asc">Остаток: по возрастанию</option>
        <option value="desc">Остаток: по убыванию</option>
      </select>
      <select id="supplier">${suppliers.map((s) => `<option>${esc(s)}</option>`).join("")}</select>
      <button id="orders">Заказы</button>
      ${isAdmin() ? `<button id="add">Добавить товар</button><button id="delete">Удалить товар</button>` : ""}
    </div>` : ""}
    <div id="list"></div>`;

  if (canSearch()) {
    $("#sort").value = state.query.sort;
    $("#supplier").value = state.query.supplier;
    $("#search").oninput = (e) => { state.query.search = e.target.value; refreshProducts(); };
    $("#sort").onchange = (e) => { state.query.sort = e.target.value; refreshProducts(); };
    $("#supplier").onchange = (e) => { state.query.supplier = e.target.value; refreshProducts(); };
    $("#orders").onclick = showOrders;
    if (isAdmin()) {
      $("#add").onclick = () => showProductForm(null);
      $("#delete").onclick = deleteProduct;
    }
  }
  await refreshProducts();
}

async function refreshProducts() {
  const products = await call("Ошибка", "Products", state.query);
  if (!products) return;
  state.products = products ?? [];
  renderProducts();
}

function renderProducts() {
  const list = $("#list");
  list.innerHTML = state.products.map(productCard).join("");
  list.querySelectorAll(".card").forEach((card) => {
    card.onclick = () => {
      state.selectedArticle = card.dataset.article;
      list.querySelectorAll(".card").forEach((c) => c.classList.toggle("selected", c === card));
    };
    card.ondblclick = () => {
      const product = state.products.find((p) => p.article === card.dataset.article);
      if (isAdmin() && product) showProductForm(product);
    };
  });
}

function productCard(p) {
  const classes = ["card"];
  if (p.discount > 15) classes.push("big-discount");
  if (p.stock === 0) classes.push("out-of-stock");
  if (p.article === state.selectedArticle) classes.push("selected");
  const discounted = Math.round((p.priceKopecks * (100 - p.discount)) / 100);
  const price = p.discount > 0
    ? `<span class="old-price">${money(p.priceKopecks)}</span>${money(discounted)}`
    : money(p.priceKopecks);
  return `
    <div class="${classes.join(" ")}" data-article="${esc(p.article)}">
      <img src="/photos/${encodeURIComponent(p.photo)}" alt="" onerror="this.onerror=null;this.src='/photos/picture.png'">
      <div>
        <p class="heading">${esc(p.category)} | ${esc(p.title)}</p>
        <p>Описание товара: ${esc(p.description)}</p>
        <p>Производитель: ${esc(p.manufacturer)}</p>
        <p>Поставщик: ${esc(p.supplier)}</p>
        <p>Цена: ${price}</p>
        <p>Единица измерения: ${esc(p.unit)}</p>
        <p>Количество на складе: ${p.stock}</p>
      </div>
      <div class="discount-box"><span>Действующая скидка</span><strong>${p.discount}%</strong></div>
    </div>`;
}

async function deleteProduct() {
  const product = state.products.find((p) => p.article === state.selectedArticle);
  if (!product) {
    await inform("Товар не выбран", "Выберите в списке товар, который нужно удалить.");
    return;
  }
  const label = `«${product.title}» (${product.article})`;
  if (!(await confirmAction("Подтверждение удаления", `Удалить товар ${label}? Это действие нельзя отменить.`))) return;
  if (await call("Удаление запрещено", "DeleteProduct", product.article)) {
    state.selectedArticle = null;
    await refreshProducts();
  }
}

// ---- Product form ----

function options(items, selected) {
  return `<option value="">— выберите —</option>` +
    items.map((i) => `<option value="${i.id}" ${i.id === selected ? "selected" : ""}>${esc(i.title)}</option>`).join("");
}

async function showProductForm(product) {
  await api.ForgetPhoto();
  const isNew = product === null;
  setPage(isNew ? "Добавление товара" : "Редактирование товара", { back: showProducts });
  const l = state.lookups;
  const photoSource = isNew || !product.photo ? "/photos/picture.png" : `/photos/${encodeURIComponent(product.photo)}`;

  view.innerHTML = `
    <div class="form">
      <label>Фото</label>
      <div class="photo-box">
        <img id="photo" src="${photoSource}" alt="" onerror="this.onerror=null;this.src='/photos/picture.png'">
        <button type="button" id="choose-photo">Выбрать фото</button>
      </div>
      <label for="article">Артикул</label>
      <input id="article" value="${esc(product?.article)}" ${isNew ? "" : "readonly"}>
      <label for="title">Наименование</label>
      <input id="title" value="${esc(product?.title)}">
      <label for="category">Категория</label>
      <select id="category">${options(l.categories, product?.categoryId)}</select>
      <label for="description">Описание</label>
      <textarea id="description" rows="3">${esc(product?.description)}</textarea>
      <label for="manufacturer">Производитель</label>
      <select id="manufacturer">${options(l.manufacturers, product?.manufacturerId)}</select>
      <label for="supplier-field">Поставщик</label>
      <select id="supplier-field">${options(l.suppliers, product?.supplierId)}</select>
      <label for="price">Цена</label>
      <input id="price" value="${product ? (product.priceKopecks / 100).toFixed(2) : ""}">
      <label for="unit">Единица измерения</label>
      <select id="unit">${options(l.units, product?.unitId)}</select>
      <label for="discount">Действующая скидка, %</label>
      <input id="discount" value="${product ? product.discount : 0}">
      <label id="sizes-title">Количество на складе по размерам</label>
      <div class="sizes" id="sizes"></div>
      <div class="full actions">
        <button id="save">Сохранить</button>
        <button id="cancel" type="button">Назад</button>
      </div>
    </div>`;

  const typed = new Map(product?.sizes.map((s) => [s.size, String(s.quantity)]));
  const renderSizes = () => {
    const category = l.categories.find((c) => c.id === Number($("#category").value));
    const box = $("#sizes");
    for (const input of box.querySelectorAll("input")) typed.set(Number(input.dataset.size), input.value);
    box.innerHTML = "";
    if (!category) return showTotal();
    for (let size = category.sizeFrom; size <= category.sizeTo; size++) {
      const label = document.createElement("label");
      label.innerHTML = `${size}<input data-size="${size}" value="${esc(typed.get(size) ?? "0")}">`;
      label.querySelector("input").oninput = showTotal;
      box.append(label);
    }
    showTotal();
  };
  const showTotal = () => {
    const total = [...$("#sizes").querySelectorAll("input")]
      .reduce((sum, input) => sum + (/^\d+$/.test(input.value) ? Number(input.value) : 0), 0);
    $("#sizes-title").textContent = `Количество на складе по размерам (всего: ${total})`;
  };

  $("#category").onchange = renderSizes;
  renderSizes();
  $("#cancel").onclick = showProducts;
  $("#choose-photo").onclick = async () => {
    try {
      const preview = await api.ChoosePhoto();
      if (preview) $("#photo").src = preview;
    } catch (error) {
      await showDialog("error", "Ошибка", String(error), ["OK"]);
    }
  };
  $("#save").onclick = async () => {
    const input = {
      article: $("#article").value,
      title: $("#title").value,
      description: $("#description").value,
      categoryId: Number($("#category").value),
      manufacturerId: Number($("#manufacturer").value),
      supplierId: Number($("#supplier-field").value),
      unitId: Number($("#unit").value),
      price: $("#price").value,
      discount: $("#discount").value,
      sizes: [...$("#sizes").querySelectorAll("input")].map((i) => ({ size: Number(i.dataset.size), quantity: i.value })),
    };
    if (await call("Проверьте данные", "SaveProduct", input, isNew)) showProducts();
  };
}

// ---- Orders ----

async function showOrders() {
  setPage("Заказы", { back: showProducts });
  state.selectedOrderId = null;
  view.innerHTML = `
    ${isAdmin() ? `<div class="tools"><button id="add">Добавить заказ</button><button id="delete">Удалить заказ</button></div>` : ""}
    <table>
      <thead><tr><th>№</th><th>Артикулы</th><th>Статус</th><th>Адрес пункта выдачи</th><th>Дата заказа</th><th>Дата выдачи</th></tr></thead>
      <tbody id="orders-body"></tbody>
    </table>`;
  if (isAdmin()) {
    $("#add").onclick = () => showOrderForm(null);
    $("#delete").onclick = deleteOrder;
  }
  await refreshOrders();
}

async function refreshOrders() {
  const orders = await call("Ошибка", "Orders");
  if (!orders) return;
  state.orders = orders;
  const body = $("#orders-body");
  body.innerHTML = orders.map((o) => `
    <tr data-id="${o.id}">
      <td>${o.id}</td><td>${esc(o.articles)}</td><td>${esc(o.status)}</td>
      <td>${esc(o.address)}</td><td>${esc(o.orderedOn)}</td><td>${esc(o.deliverOn)}</td>
    </tr>`).join("");
  body.querySelectorAll("tr").forEach((row) => {
    row.onclick = () => {
      state.selectedOrderId = Number(row.dataset.id);
      body.querySelectorAll("tr").forEach((r) => r.classList.toggle("selected", r === row));
    };
    row.ondblclick = () => {
      const order = state.orders.find((o) => o.id === Number(row.dataset.id));
      if (isAdmin() && order) showOrderForm(order);
    };
  });
}

async function deleteOrder() {
  if (state.selectedOrderId === null) {
    await inform("Заказ не выбран", "Выберите в списке заказ, который нужно удалить.");
    return;
  }
  if (!(await confirmAction("Подтверждение удаления", `Удалить заказ № ${state.selectedOrderId}? Это действие нельзя отменить.`))) return;
  if (await call("Ошибка", "DeleteOrder", state.selectedOrderId)) await refreshOrders();
}

function showOrderForm(order) {
  const isNew = order === null;
  setPage(isNew ? "Добавление заказа" : "Редактирование заказа", { back: showOrders });
  const l = state.lookups;
  const today = new Date().toISOString().slice(0, 10);
  view.innerHTML = `
    <div class="form">
      <label for="composition">Артикулы и количество</label>
      <input id="composition" placeholder="А112Т4, 2, G843H5, 1" value="${esc(order?.composition)}">
      <label for="status">Статус заказа</label>
      <select id="status">${options(l.statuses, order?.statusId)}</select>
      <label for="pickup">Адрес пункта выдачи</label>
      <select id="pickup">${options(l.pickupPoints, order?.pickupPointId)}</select>
      <label for="ordered">Дата заказа</label>
      <input id="ordered" type="date" value="${order?.orderedOn ?? today}">
      <label for="deliver">Дата выдачи</label>
      <input id="deliver" type="date" value="${order?.deliverOn ?? ""}">
      <div class="full actions">
        <button id="save">Сохранить</button>
        <button id="cancel" type="button">Назад</button>
      </div>
    </div>`;
  $("#cancel").onclick = showOrders;
  $("#save").onclick = async () => {
    const input = {
      id: order?.id ?? 0,
      composition: $("#composition").value,
      statusId: Number($("#status").value),
      pickupPointId: Number($("#pickup").value),
      orderedOn: $("#ordered").value,
      deliverOn: $("#deliver").value,
    };
    if (await call("Проверьте данные", "SaveOrder", input)) showOrders();
  };
}

showLogin();
