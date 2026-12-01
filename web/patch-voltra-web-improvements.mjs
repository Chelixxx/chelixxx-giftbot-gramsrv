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

function replaceBlock(file, startMarker, endMarker, replacement, label) {
  const filePath = path.join(root, file);
  const source = fs.readFileSync(filePath, 'utf8');
  const start = source.indexOf(startMarker);
  if(start < 0 || source.indexOf(startMarker, start + 1) >= 0) {
    throw new Error('Patch "' + label + '" expected one start marker in ' + file + '.');
  }
  const end = source.indexOf(endMarker, start + startMarker.length);
  if(end < 0) throw new Error('Patch "' + label + '" could not find its end marker in ' + file + '.');
  fs.writeFileSync(filePath, source.slice(0, start) + replacement + source.slice(end), 'utf8');
}

// VOLTRA referrals: capture invite links on this origin and redeem only after real account auth.
replaceOnce(
  'src/index.ts',
  '  rootScope.managers = getProxiedManagers();',
  [
    '  rootScope.managers = getProxiedManagers();',
    '',
    '  const VOLTRA_REFERRAL_PENDING_KEY = "voltra.pendingReferral.v1";',
    '  const VOLTRA_REFERRAL_ACTION_KEY = "voltra.pendingReferralAction.v1";',
    '  let voltraReferralBusy = false;',
    '  try {',
    '    const referralParams = new URLSearchParams(window.location.search);',
    '    const incomingCode = (referralParams.get("voltra_ref") || "").trim().toUpperCase();',
    '    const incomingAction = referralParams.get("voltra_action");',
    '    if(/^[A-F0-9]{10}$/.test(incomingCode)) {',
    '      localStorage.setItem(VOLTRA_REFERRAL_PENDING_KEY, incomingCode);',
    '    }',
    '    if(incomingAction === "referral") {',
    '      localStorage.setItem(VOLTRA_REFERRAL_ACTION_KEY, "create");',
    '    }',
    '    if(incomingCode || incomingAction === "referral") {',
    '      const cleanUrl = new URL(window.location.href);',
    '      cleanUrl.searchParams.delete("voltra_ref");',
    '      cleanUrl.searchParams.delete("voltra_action");',
    '      history.replaceState(history.state, "", cleanUrl.toString());',
    '    }',
    '  } catch(error) {',
    '    console.warn("VOLTRA referral link could not be stored in this browser.", error);',
    '  }',
    '',
    '  const processVoltraReferral = async() => {',
    '    if(voltraReferralBusy || !rootScope.myId || !rootScope.managers?.appMessagesManager?.sendText) return;',
    '    let code = "";',
    '    let createLink = false;',
    '    try {',
    '      code = (localStorage.getItem(VOLTRA_REFERRAL_PENDING_KEY) || "").trim().toUpperCase();',
    '      createLink = localStorage.getItem(VOLTRA_REFERRAL_ACTION_KEY) === "create";',
    '    } catch(error) { return; }',
    '    if(!/^[A-F0-9]{10}$/.test(code)) code = "";',
    '    const commands = [];',
    '    if(code) commands.push({command: "/referral_claim " + code, kind: "claim"});',
    '    if(createLink) commands.push({command: "/referral", kind: "create"});',
    '    if(!commands.length) return;',
    '    voltraReferralBusy = true;',
    '    try {',
    '      for(const item of commands) {',
    '        await rootScope.managers.appMessagesManager.sendText({peerId: rootScope.myId, text: item.command});',
    '        if(item.kind === "claim") localStorage.removeItem(VOLTRA_REFERRAL_PENDING_KEY);',
    '        if(item.kind === "create") localStorage.removeItem(VOLTRA_REFERRAL_ACTION_KEY);',
    '      }',
    '      console.info("VOLTRA referral command accepted by the authenticated account.");',
    '    } catch(error) {',
    '      const errorType = String((error as any)?.type || (error as any)?.message || "");',
    '      if(/REFERRAL_(CODE_INVALID|SELF_NOT_ALLOWED|ALREADY_CLAIMED)/.test(errorType)) {',
    '        localStorage.removeItem(VOLTRA_REFERRAL_PENDING_KEY);',
    '      }',
    '      console.warn("VOLTRA referral command was not accepted; pending data was kept when retry may help.", error);',
    '    } finally {',
    '      voltraReferralBusy = false;',
    '    }',
    '  };',
    '  rootScope.addEventListener("user_auth", () => { void processVoltraReferral(); });',
    '  rootScope.addEventListener("account_logged_in", () => { void processVoltraReferral(); });',
    '  if(rootScope.myId) void processVoltraReferral();'
  ].join('\n'),
  'Connect invite links to the authenticated VOLTRA account'
);

// Login: a single bounded request, no duplicate submits, and no stale navigation.
replaceOnce(
  'src/pages/cards/SignInCard.tsx',
  '  let cancelled = false;\n',
  '  let cancelled = false;\n  let activeSubmitId = 0;\n  let submitTimeout: number | undefined;\n',
  'Track a single active login attempt'
);

const submitFunction = [
"  function onSubmit(e?: Event) {",
"    if(e) cancelEvent(e);",
"    if(cancelled || submitting()) return;",
"",
"    const attemptId = ++activeSubmitId;",
"    const clearSubmitTimeout = () => {",
"      if(submitTimeout !== undefined) {",
"        window.clearTimeout(submitTimeout);",
"        submitTimeout = undefined;",
"      }",
"    };",
"",
"    setSubmitting(true);",
"    telEl.classList.remove('error');",
"    setNextContent(",
"      <>",
"        {i18n('PleaseWait')}",
"        <svg xmlns=\"http://www.w3.org/2000/svg\" class=\"preloader-circular\" viewBox=\"25 25 50 50\">",
"          <circle class=\"preloader-path\" cx=\"50\" cy=\"50\" r=\"20\" fill=\"none\" stroke-miterlimit=\"10\"/>",
"        </svg>",
"      </>",
"    );",
"",
"    const phone_number = telInputField.value;",
"    let request: Promise<any>;",
"    try {",
"      request = managers.apiManager.invokeApi('auth.sendCode', {",
"        phone_number,",
"        api_id: App.id,",
"        api_hash: App.hash,",
"        settings: {",
"          _: 'codeSettings',",
"          pFlags: {}",
"        }",
"      });",
"    } catch(error) {",
"      clearSubmitTimeout();",
"      setSubmitting(false);",
"      console.error('VOLTRA auth.sendCode could not be started:', error);",
"      setNextContent('Не удалось начать вход. Проверьте соединение и попробуйте ещё раз.');",
"      return;",
"    }",
"",
"    const timeoutRequest = new Promise<never>((_resolve, reject) => {",
"      submitTimeout = window.setTimeout(() => reject({type: 'NETWORK_TIMEOUT'}), 25000);",
"    });",
"",
"    Promise.race([request, timeoutRequest]).then(async(code) => {",
"      if(cancelled || attemptId !== activeSubmitId) return;",
"      clearSubmitTimeout();",
"",
"      if(code._ === 'auth.sentCodeSuccess') {",
"        const {authorization} = code;",
"        if(authorization._ === 'auth.authorization') {",
"          await managers.apiManager.setUser(authorization.user);",
"          if(cancelled || attemptId !== activeSubmitId) return;",
"          toIm();",
"          return;",
"        }",
"      }",
"",
"      navigate({",
"        name: 'authCode',",
"        payload: Object.assign(code as any, {phone_number})",
"      });",
"    }).catch((err) => {",
"      if(cancelled || attemptId !== activeSubmitId) return;",
"      clearSubmitTimeout();",
"      setSubmitting(false);",
"",
"      const errorType = String(err?.type || err?.message || 'NETWORK_ERROR');",
"      switch(errorType) {",
"        case 'PHONE_NUMBER_INVALID':",
"          telInputField.setError();",
"          replaceContent(telInputField.label, i18n('Login.PhoneLabelInvalid'));",
"          telEl.classList.add('error');",
"          setNextContent(i18n('Login.Next'));",
"          break;",
"        case 'NETWORK_TIMEOUT':",
"          console.error('VOLTRA auth.sendCode timed out:', err);",
"          setNextContent('Сервер не ответил за 25 секунд. Проверьте соединение и повторите попытку.');",
"          break;",
"        default:",
"          console.error('VOLTRA auth.sendCode error:', err);",
"          setNextContent(errorType);",
"          break;",
"      }",
"    });",
"  }"
].join('\n');

replaceBlock(
  'src/pages/cards/SignInCard.tsx',
  '  function onSubmit(e?: Event) {',
  '\n  /* ---------- DC pre-warm cascade ---------- */',
  submitFunction,
  'Replace login submission with bounded, single-flight request handling'
);

const oldCountryResult = [
"    }).then((nearestDcResult) => {",
"      if(cancelled) return;",
"      if(!countryInputField.value.length && !telInputField.value.length) {",
"        countryInputField.selectCountryByIso2(nearestDcResult.country);",
"      }",
"    });"
].join('\n');
const newCountryResult = [
"    }).then((nearestDcResult) => {",
"      if(cancelled) return;",
"      if(!countryInputField.value.length && !telInputField.value.length) {",
"        countryInputField.selectCountryByIso2(nearestDcResult.country);",
"      }",
"    }).catch((error) => {",
"      if(!cancelled) {",
"        console.warn('VOLTRA DC pre-warm failed; the login request can still retry on demand.', error);",
"      }",
"    });"
].join('\n');
replaceOnce(
  'src/pages/cards/SignInCard.tsx',
  oldCountryResult,
  newCountryResult,
  'Handle nearest-DC pre-warm failures without an unhandled rejection'
);

replaceOnce(
  'src/pages/cards/SignInCard.tsx',
  '            managers.apiManager.getNetworkerVoid(dcId).finally(g);',
  "            managers.apiManager.getNetworkerVoid(dcId).catch((error) => {\n              console.debug('VOLTRA optional DC pre-warm skipped:', dcId, error);\n            }).finally(g);",
  'Continue optional DC pre-warm after an individual DC failure'
);

replaceOnce(
  'src/pages/cards/SignInCard.tsx',
  [
    '  onCleanup(() => {',
    '    cancelled = true;',
    '    cancelFocus?.();',
    '  });'
  ].join('\n'),
  [
    '  onCleanup(() => {',
    '    cancelled = true;',
    '    activeSubmitId++;',
    '    if(submitTimeout !== undefined) {',
    '      window.clearTimeout(submitTimeout);',
    '      submitTimeout = undefined;',
    '    }',
    '    cancelFocus?.();',
    '  });'
  ].join('\n'),
  'Cancel stale login attempts and timers on unmount'
);

// Gift media: if an animation payload fails, restore its real static Telegram preview.
const oldGiftRender = [
'    element.middlewareHelper ??= middleware ? middleware.create() : getMiddleware();',
'',
'    // * This will wrap only a thumb',
'    /* !doc.animated &&  */ wrapSticker({',
'      doc,',
'      div: element,',
'      lazyLoadQueue: this.regularLazyLoadQueue,',
'      group: this.group,',
'      onlyThumb: onlyThumbOverride ?? doc.animated,',
'      loadPromises,',
'      middleware: element.middlewareHelper.get(),',
'      ...(doc.animated ? {} : this.visibleRenderOptions || {})',
'    });'
].join('\n');

const newGiftRender = [
'    element.middlewareHelper ??= middleware ? middleware.create() : getMiddleware();',
'    if(onlyThumbOverride === false) {',
"      element.dataset.voltraGiftTile = '1';",
'    }',
'',
'    const renderOptions = {',
'      doc,',
'      div: element,',
'      lazyLoadQueue: this.regularLazyLoadQueue,',
'      group: this.group,',
'      onlyThumb: onlyThumbOverride ?? doc.animated,',
'      loadPromises,',
'      middleware: element.middlewareHelper.get(),',
'      ...(doc.animated ? {} : this.visibleRenderOptions || {})',
'    };',
'',
'    wrapSticker(renderOptions).catch(async(error) => {',
'      if(onlyThumbOverride !== false || !element.isConnected) return;',
'      const activeMiddleware = element.middlewareHelper?.get();',
'      if(!activeMiddleware || !activeMiddleware()) return;',
'',
"      console.warn('VOLTRA gift animation failed; loading its static preview:', doc.id, error);",
"      element.classList.add('gift-sticker-thumb-fallback');",
'      element.replaceChildren();',
'      try {',
'        await wrapSticker({',
'          ...renderOptions,',
'          lazyLoadQueue: null,',
'          onlyThumb: true,',
'          static: true,',
'          play: false,',
'          loop: false',
'        });',
'      } catch(fallbackError) {',
"        console.error('VOLTRA gift preview is unavailable:', doc.id, fallbackError);",
'      }',
'    });'
].join('\n');

replaceOnce(
  'src/components/emoticonsDropdown/tabs/SuperStickerRenderer.ts',
  oldGiftRender,
  newGiftRender,
  'Use document thumbnail fallback when a profile gift cannot render'
);

const oldVisibleRender = [
'    const promise = wrapSticker({',
'      doc,',
'      div: element,',
'      width: size,',
'      height: size,',
'      lazyLoadQueue: null,',
'      group: this.group,',
'      onlyThumb: false,',
'      play: true,',
'      loop: true,',
'      withLock: this.withLock,',
'      middleware: element.middlewareHelper.get(),',
'      ...(this.visibleRenderOptions || {})',
'    }).then(({render}) => render);'
].join('\n');

const newVisibleRender = [
'    const renderOptions = {',
'      doc,',
'      div: element,',
'      width: size,',
'      height: size,',
'      lazyLoadQueue: null,',
'      group: this.group,',
'      onlyThumb: false,',
'      play: true,',
'      loop: true,',
'      withLock: this.withLock,',
'      middleware: element.middlewareHelper.get(),',
'      ...(this.visibleRenderOptions || {})',
'    };',
'',
'    const promise = wrapSticker(renderOptions).then(({render}) => render).catch(async(error) => {',
"      if(element.dataset.voltraGiftTile !== '1' || !element.isConnected) {",
'        throw error;',
'      }',
'      const activeMiddleware = element.middlewareHelper?.get();',
'      if(!activeMiddleware || !activeMiddleware()) return undefined;',
'',
"      console.warn('VOLTRA gift animation could not be played; restoring its static preview:', docId, error);",
"      element.classList.add('gift-sticker-thumb-fallback');",
'      element.replaceChildren();',
'      await wrapSticker({',
'        ...renderOptions,',
'        lazyLoadQueue: null,',
'        onlyThumb: true,',
'        static: true,',
'        play: false,',
'        loop: false',
'      });',
'      return undefined;',
'    });'
].join('\n');

replaceOnce(
  'src/components/emoticonsDropdown/tabs/SuperStickerRenderer.ts',
  oldVisibleRender,
  newVisibleRender,
  'Keep a gift preview visible when its animation fails while scrolling'
);

// Desktop profile gift grids use the space available in the profile pane;
// touch/mobile keeps its familiar three-column layout.
replaceOnce(
  'src/components/stargifts/stargiftsGrid.module.scss',
  [
    '  &.viewProfile {',
    '    @include respond-to(handhelds) {',
    '      max-width: 380px;',
    '    }',
    '  }'
  ].join('\n'),
  [
    '  &.viewProfile {',
    '    width: 100%;',
    '    max-width: none;',
    '    grid-template-columns: repeat(auto-fill, minmax(96px, 1fr));',
    '',
    '    @include respond-to(handhelds) {',
    '      max-width: 380px;',
    '      grid-template-columns: repeat(3, minmax(0, 1fr));',
    '    }',
    '  }'
  ].join('\n'),
  'Expand profile gift grid naturally on desktop while preserving the mobile layout'
);

console.log('[VOLTRA] Login retry, gift media fallback and desktop gift-grid patches applied.');
