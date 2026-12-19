import fs from 'node:fs';
import path from 'node:path';

const root = process.argv[2];
if(!root) throw new Error('Pass the extracted Web client directory.');

function replaceOnce(file, oldText, newText, label) {
  const filePath = path.join(root, file);
  const source = fs.readFileSync(filePath, 'utf8');
  const count = source.split(oldText).length - 1;
  if(count !== 1) throw new Error('Patch "' + label + '" expected exactly one match in ' + file + ', found ' + count + '.');
  fs.writeFileSync(filePath, source.replace(oldText, newText), 'utf8');
}

// Send authenticated VOLTRA wallet commands through the existing MTProto session.
// The RPC response is read directly; it is deliberately not inserted into Saved Messages.
replaceOnce(
  'src/lib/appManagers/appMessagesManager.ts',
  '  public async sendText(\n',
  `  public async requestVoltrixWallet(command: string): Promise<any> {
    const normalized = command.trim();
    if(!/^(balance|market|list\\s+\\S+\\s+\\S+|cancel\\s+[0-9a-f-]{36}|transfer\\s+\\d+\\s+\\S+(?:\\s+.*)?)$/i.test(normalized)) {
      throw new Error('VOLTRIX_REQUEST_INVALID');
    }
    const updates = await this.apiManager.invokeApi('messages.sendMessage', {
      peer: {_:'inputPeerSelf'},
      message: '/voltrix ' + normalized,
      random_id: randomLong()
    });
    const envelope = (updates as any)?.updates?.find((item: any) =>
      item?._ === 'updateNewMessage' &&
      typeof item.message?.message === 'string' &&
      item.message.message.startsWith('__VOLTRIX__')
    );
    if(!envelope) throw new Error('VOLTRIX_RESPONSE_MISSING');
    try {
      return JSON.parse(envelope.message.message.slice('__VOLTRIX__'.length));
    } catch {
      throw new Error('VOLTRIX_RESPONSE_INVALID');
    }
  }

  public async sendText(
`,
  'Add authenticated VOLTRIX RPC client'
);

// Compact, Android-friendly wallet popup inside VOLTRA Web.
const popup = `import PopupElement from '@components/popups/index';
import rootScope from '@lib/rootScope';

function el<K extends keyof HTMLElementTagNameMap>(tag: K, text = ''): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  node.textContent = text;
  return node;
}

export default class PopupVoltraWallet extends PopupElement {
  private balanceValue: HTMLElement;
  private heldValue: HTMLElement;
  private averageValue: HTMLElement;
  private marketRows: HTMLElement;
  private status: HTMLElement;
  private amountInput: HTMLInputElement;
  private priceInput: HTMLInputElement;
  private recipientInput: HTMLInputElement;
  private transferAmountInput: HTMLInputElement;
  private transferMemoInput: HTMLInputElement;
  private balanceUserId = 0;
  private busy = false;

  constructor() {
    super('popup-peer popup-voltra-wallet', {
      body: true,
      closable: true,
      overlayClosable: true,
      scrollable: true
    });

    this.title.textContent = 'VOLTRA Wallet · VOLTRIX';

    const wrap = el('div');
    wrap.style.cssText = 'display:grid;gap:14px;min-width:0;padding:4px 0 8px;';

    const balanceCard = el('div');
    balanceCard.style.cssText = 'padding:20px;border-radius:20px;background:linear-gradient(135deg,#38265f,#191426);border:1px solid #55417d;';
    const label = el('div', 'Доступный баланс');
    label.style.cssText = 'font-size:11px;color:#c7b9ef;letter-spacing:.08em;text-transform:uppercase;';
    this.balanceValue = el('div', '—');
    this.balanceValue.style.cssText = 'font-size:38px;font-weight:800;letter-spacing:-.05em;margin:10px 0 2px;color:#fff;';
    const ticker = el('div', 'VLTR · VOLTRIX');
    ticker.style.cssText = 'font-size:12px;color:#b9a5ff;font-weight:700;';
    this.heldValue = el('div', 'Зарезервировано: — VLTR');
    this.heldValue.style.cssText = 'font-size:11px;color:#c0b5d4;margin-top:12px;';
    balanceCard.append(label, this.balanceValue, ticker, this.heldValue);

    const marketCard = el('div');
    marketCard.style.cssText = 'padding:16px;border:1px solid #3a324e;border-radius:16px;background:#171421;';
    const marketTitle = el('div', 'Средняя цена предложений');
    marketTitle.style.cssText = 'font-size:12px;color:#aaa0bf;';
    this.averageValue = el('div', '— ⭐ / VLTR');
    this.averageValue.style.cssText = 'font-size:26px;font-weight:800;color:#c5b3ff;margin-top:8px;';
    const avgNote = el('div', 'Почасовой снимок активных объявлений');
    avgNote.style.cssText = 'font-size:10px;color:#8f879f;margin-top:5px;';
    marketCard.append(marketTitle, this.averageValue, avgNote);

    const listingCard = el('div');
    listingCard.style.cssText = 'display:grid;gap:9px;padding:16px;border:1px solid #3a324e;border-radius:16px;background:#171421;';
    const listingTitle = el('div', 'Выставить VLTR');
    listingTitle.style.cssText = 'font-size:14px;font-weight:800;';
    const fieldStyle = 'width:100%;height:44px;padding:10px 12px;border-radius:11px;border:1px solid #3a324e;background:#0f0d17;color:white;font:inherit;box-sizing:border-box;';
    this.amountInput = el('input') as HTMLInputElement;
    this.amountInput.type = 'number';
    this.amountInput.min = '0.000001';
    this.amountInput.step = '0.000001';
    this.amountInput.value = '1';
    this.amountInput.placeholder = 'Количество VLTR';
    this.amountInput.style.cssText = fieldStyle;
    this.priceInput = el('input') as HTMLInputElement;
    this.priceInput.type = 'number';
    this.priceInput.min = '0.000001';
    this.priceInput.step = '0.000001';
    this.priceInput.value = '15';
    this.priceInput.placeholder = 'Цена за 1 VLTR в ⭐';
    this.priceInput.style.cssText = fieldStyle;
    const publish = el('button', 'Выставить объявление');
    publish.type = 'button';
    publish.style.cssText = 'height:44px;border:0;border-radius:12px;background:linear-gradient(135deg,#b39bff,#8966e9);color:#161123;font-weight:800;';
    publish.addEventListener('click', () => void this.publishListing(publish));
    listingCard.append(listingTitle, this.amountInput, this.priceInput, publish);

    const sendCard = el('div');
    sendCard.style.cssText = 'display:grid;gap:9px;padding:16px;border:1px solid #3a324e;border-radius:16px;background:#171421;';
    const sendTitle = el('div', 'Перевести VLTR');
    sendTitle.style.cssText = 'font-size:14px;font-weight:800;';
    const sendNote = el('div', 'Внутренний перевод по ID аккаунта VOLTRA.');
    sendNote.style.cssText = 'font-size:10px;color:#958ca8;';
    this.recipientInput = el('input') as HTMLInputElement;
    this.recipientInput.type = 'number';
    this.recipientInput.min = '1';
    this.recipientInput.step = '1';
    this.recipientInput.placeholder = 'ID получателя VOLTRA';
    this.recipientInput.style.cssText = fieldStyle;
    this.transferAmountInput = el('input') as HTMLInputElement;
    this.transferAmountInput.type = 'number';
    this.transferAmountInput.min = '0.000001';
    this.transferAmountInput.step = '0.000001';
    this.transferAmountInput.placeholder = 'Количество VLTR';
    this.transferAmountInput.style.cssText = fieldStyle;
    this.transferMemoInput = el('input') as HTMLInputElement;
    this.transferMemoInput.type = 'text';
    this.transferMemoInput.maxLength = 100;
    this.transferMemoInput.placeholder = 'Комментарий (необязательно)';
    this.transferMemoInput.style.cssText = fieldStyle;
    const sendButton = el('button', 'Перевести');
    sendButton.type = 'button';
    sendButton.style.cssText = 'height:44px;border:0;border-radius:12px;background:#33264d;color:#eee8ff;font-weight:800;';
    sendButton.addEventListener('click', () => void this.sendTransfer(sendButton));
    sendCard.append(sendTitle, sendNote, this.recipientInput, this.transferAmountInput, this.transferMemoInput, sendButton);

    const offersCard = el('div');
    offersCard.style.cssText = 'display:grid;gap:9px;';
    const offersTitle = el('div', 'Предложения пользователей');
    offersTitle.style.cssText = 'font-size:14px;font-weight:800;';
    this.marketRows = el('div');
    this.marketRows.style.cssText = 'display:grid;gap:8px;';
    offersCard.append(offersTitle, this.marketRows);

    this.status = el('div', 'Подключаемся к VOLTRA…');
    this.status.style.cssText = 'font-size:11px;color:#9e96b0;min-height:16px;';

    const refresh = el('button', 'Обновить данные');
    refresh.type = 'button';
    refresh.style.cssText = 'height:40px;border:1px solid #3a324e;border-radius:12px;background:#201b2d;color:#eae5ff;font-weight:700;';
    refresh.addEventListener('click', () => void this.refresh());

    wrap.append(balanceCard, marketCard, sendCard, listingCard, offersCard, refresh, this.status);
    this.body.append(wrap);
    this.show();
    void this.refresh();
  }

  private async request(command: string): Promise<any> {
    return rootScope.managers.appMessagesManager.requestVoltrixWallet(command);
  }

  private async sendTransfer(button: HTMLButtonElement) {
    if(this.busy) return;
    const recipient = this.recipientInput.value.trim();
    const amount = this.transferAmountInput.value.trim();
    const memo = this.transferMemoInput.value.trim().replace(/\\s+/g, ' ');
    if(!/^\\d+$/.test(recipient) || Number(recipient) <= 0 || !amount || Number(amount) <= 0) {
      this.status.textContent = 'Укажи ID получателя и корректное количество VLTR.';
      return;
    }
    if(Number(recipient) === this.balanceUserId) {
      this.status.textContent = 'Нельзя переводить VLTR самому себе.';
      return;
    }
    this.busy = true;
    button.disabled = true;
    this.status.textContent = 'Выполняем внутренний перевод…';
    try {
      const result = await this.request('transfer ' + recipient + ' ' + amount + (memo ? ' ' + memo : ''));
      if(!result?.ok) throw new Error(result?.error || 'TRANSFER_FAILED');
      this.status.textContent = 'Перевод выполнен. ID операции: ' + result.transfer_id;
      this.transferAmountInput.value = '';
      this.transferMemoInput.value = '';
      await this.refreshAfterPublish();
    } catch(error) {
      this.status.textContent = 'Перевод не выполнен: ' + String((error as any)?.message || error);
    } finally {
      button.disabled = false;
      this.busy = false;
    }
  }

  private async cancelListing(id: string, button: HTMLButtonElement) {
    if(this.busy) return;
    this.busy = true;
    button.disabled = true;
    this.status.textContent = 'Снимаем объявление и возвращаем VLTR в доступный баланс…';
    try {
      const result = await this.request('cancel ' + id);
      if(!result?.ok) throw new Error(result?.error || 'CANCEL_FAILED');
      this.status.textContent = 'Объявление снято.';
      await this.refreshAfterPublish();
    } catch(error) {
      this.status.textContent = 'Не удалось снять объявление: ' + String((error as any)?.message || error);
    } finally {
      button.disabled = false;
      this.busy = false;
    }
  }

  private async refresh() {
    if(this.busy) return;
    this.busy = true;
    this.status.textContent = 'Загружаем данные…';
    try {
      const [balance, market] = await Promise.all([this.request('balance'), this.request('market')]);
      if(!balance?.ok || !market?.ok) throw new Error(balance?.error || market?.error || 'VOLTRIX_UNAVAILABLE');
      this.balanceUserId = Number(balance.balance.user_id || 0);
      this.balanceValue.textContent = balance.balance.available + ' VLTR';
      this.heldValue.textContent = 'Зарезервировано: ' + balance.balance.held + ' VLTR';
      this.averageValue.textContent = market.market.average_ask_stars_per_vltr
        ? market.market.average_ask_stars_per_vltr + ' ⭐ / VLTR'
        : 'Недостаточно объявлений';
      this.marketRows.replaceChildren();
      for(const offer of market.market.listings || []) {
        const row = el('div');
        row.style.cssText = 'display:flex;justify-content:space-between;align-items:center;gap:8px;padding:11px 12px;border:1px solid #332c43;border-radius:12px;background:#14111d;';
        const left = el('div', 'Аккаунт #' + offer.seller_user_id + ' · ' + offer.remaining + ' VLTR');
        left.style.cssText = 'font-size:11px;color:#b8b0c9;';
        const right = el('div', offer.ask_stars_per_vltr + ' ⭐');
        right.style.cssText = 'font-size:12px;font-weight:800;white-space:nowrap;color:#c8b7ff;';
        row.append(left, right);
        if(Number(offer.seller_user_id) === this.balanceUserId) {
          const cancel = el('button', 'Снять');
          cancel.type = 'button';
          cancel.style.cssText = 'border:1px solid #51466a;border-radius:9px;background:#211b30;color:#d9ceff;padding:7px 9px;font-size:10px;font-weight:700;';
          cancel.addEventListener('click', () => void this.cancelListing(offer.id, cancel));
          row.append(cancel);
        }
        this.marketRows.append(row);
      }
      if(!this.marketRows.childElementCount) this.marketRows.append(el('div', 'Пока нет активных объявлений.'));
      this.status.textContent = 'Снимок рынка: ' + new Date(market.market.hour_at).toLocaleString();
    } catch(error) {
      this.status.textContent = 'Не удалось получить данные: ' + String((error as any)?.message || error);
    } finally {
      this.busy = false;
    }
  }

  private async publishListing(button: HTMLButtonElement) {
    if(this.busy) return;
    const amount = this.amountInput.value.trim();
    const price = this.priceInput.value.trim();
    if(!amount || Number(amount) <= 0 || !price || Number(price) <= 0) {
      this.status.textContent = 'Укажи корректное количество и цену.';
      return;
    }
    this.busy = true;
    button.disabled = true;
    this.status.textContent = 'Резервируем VLTR и создаём объявление…';
    try {
      const result = await this.request('list ' + amount + ' ' + price);
      if(!result?.ok) throw new Error(result?.error || 'LISTING_FAILED');
      this.status.textContent = 'Объявление создано: ' + result.listing.id;
      await this.refreshAfterPublish();
    } catch(error) {
      this.status.textContent = 'Не удалось выставить объявление: ' + String((error as any)?.message || error);
    } finally {
      button.disabled = false;
      this.busy = false;
    }
  }

  private async refreshAfterPublish() {
    const [balance, market] = await Promise.all([this.request('balance'), this.request('market')]);
    if(balance?.ok) {
      this.balanceUserId = Number(balance.balance.user_id || 0);
      this.balanceValue.textContent = balance.balance.available + ' VLTR';
      this.heldValue.textContent = 'Зарезервировано: ' + balance.balance.held + ' VLTR';
    }
    if(market?.ok) {
      this.averageValue.textContent = market.market.average_ask_stars_per_vltr
        ? market.market.average_ask_stars_per_vltr + ' ⭐ / VLTR'
        : 'Недостаточно объявлений';
      this.marketRows.replaceChildren();
      for(const offer of market.market.listings || []) {
        const row = el('div');
        row.style.cssText = 'display:flex;justify-content:space-between;gap:8px;padding:11px 12px;border:1px solid #332c43;border-radius:12px;background:#14111d;';
        row.append(el('div', 'Аккаунт #' + offer.seller_user_id + ' · ' + offer.remaining + ' VLTR'), el('b', offer.ask_stars_per_vltr + ' ⭐'));
        this.marketRows.append(row);
      }
    }
  }
}
`;
const popupPath = path.join(root, 'src/components/popups/voltraWallet.ts');
fs.writeFileSync(popupPath, popup, 'utf8');

replaceOnce(
  'src/components/sidebarLeft/index.ts',
  "import rootScope from '@lib/rootScope';",
  "import rootScope from '@lib/rootScope';\nimport PopupElement from '@components/popups';\nimport PopupVoltraWallet from '@components/popups/voltraWallet';",
  'Import VOLTRA Wallet popup into sidebar'
);
replaceOnce(
  'src/components/sidebarLeft/index.ts',
  "    const menuButtons: (ButtonMenuItemOptions & {verify?: () => boolean | Promise<boolean>})[] = [{\n      icon: 'plus',",
  "    const menuButtons: (ButtonMenuItemOptions & {verify?: () => boolean | Promise<boolean>})[] = [{\n      icon: 'wallet',\n      text: 'VOLTRA Wallet',\n      onClick: () => { PopupElement.createPopup(PopupVoltraWallet, {}); },\n      separator: true\n    }, {\n      icon: 'plus',",
  'Add VOLTRA Wallet to the sidebar menu'
);

// Wallet APK deep-links to the real VOLTRA Web client. After account login this
// opens the same MTProto-backed wallet panel, not the local demo HTML.
replaceOnce(
  'src/index.ts',
  "import PopupElement from '@components/popups';",
  "import PopupElement from '@components/popups';\nimport PopupVoltraWallet from '@components/popups/voltraWallet';",
  'Import the wallet popup for the app deep link'
);
replaceOnce(
  'src/index.ts',
  '  rootScope.managers = getProxiedManagers();',
  [
    '  rootScope.managers = getProxiedManagers();',
    '  let voltraWalletLaunchPending = new URLSearchParams(window.location.search).get("voltra_wallet") === "1";',
    '  if(voltraWalletLaunchPending) {',
    '    const cleanUrl = new URL(window.location.href);',
    '    cleanUrl.searchParams.delete("voltra_wallet");',
    '    history.replaceState(history.state, "", cleanUrl.toString());',
    '    const openVoltraWalletAfterAuth = () => {',
    '      if(!voltraWalletLaunchPending || !rootScope.myId) return;',
    '      voltraWalletLaunchPending = false;',
    '      window.setTimeout(() => PopupElement.createPopup(PopupVoltraWallet, {}), 700);',
    '    };',
    '    rootScope.addEventListener("user_auth", openVoltraWalletAfterAuth);',
    '    rootScope.addEventListener("account_logged_in", openVoltraWalletAfterAuth);',
    '    openVoltraWalletAfterAuth();',
    '  }'
  ].join('\n'),
  'Open the authenticated wallet panel after an APK launch'
);

console.log('[VOLTRA] Connected VOLTRIX wallet popup to the authenticated MTProto client.');
