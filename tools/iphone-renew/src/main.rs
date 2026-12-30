// iphone-renew：iPhone に入っている LiveContainer と WebDriverAgent の期限を、PC から延ばす道具（Windows 用）。
//
// やること：Apple から新しいプロファイル（7 日の期限の証明書）を取り、iPhone に入れるだけ。アプリは入れ直さない
// （SideStore の「更新」と同じやり方。アプリの中のデータには触らない）。
// 成功の決まり：入れたあとに iPhone の中のプロファイルを読み直し、対象の全部の期限が本当に延びていたときだけ RESULT=OK。
//
//   iphone-renew status             … 今の期限を読むだけ（Apple にはつながない）
//   iphone-renew renew              … 期限を延ばす
//   iphone-renew renew --wrong-anisette … わざと失敗させる試し（Apple のログインまで行かない）
//
// ログイン：iloader が Windows の資格情報マネージャーに保存したものと、iloader の Anisette の状態を使う（カオルの許可 2026-12-30）。
// パスワード・メールアドレスは画面にも記録にも出さない。確認コードを求められたら入力せずに止める（終わりのコード 4）。
use idevice::{
    IdeviceService,
    misagent::MisagentClient,
    usbmuxd::{UsbmuxdAddr, UsbmuxdConnection},
};
use isideload::{
    anisette::{AnisetteClientInfo, remote_v3::RemoteV3AnisetteProvider},
    auth::apple_account::{AppleAccount, TwoFactorCallbackParams, TwoFactorCallbackResponse},
    dev::{app_ids::AppIdsApi, developer_session::DeveloperSession, teams::TeamsApi},
    util::keyring_storage::KeyringStorage,
};
use plist::{Dictionary, Value};
use std::{
    collections::BTreeMap,
    process::exit,
    sync::atomic::{AtomicBool, Ordering},
    time::{Duration, SystemTime, UNIX_EPOCH},
};

// 期限を延ばすアプリ（うしろにチームの番号が付く）
const TARGETS: [(&str, &str); 2] = [
    ("LiveContainer", "com.kdt.livecontainer."),
    ("WebDriverAgent", "com.facebook.WebDriverAgentRunner.xctrunner."),
];
// App ID の設定の中の「App Groups」の番号
const APP_GROUPS: &str = "APG3427HIY";
const ANISETTE: &str = "https://ani.iloader.app";
static ASKED_2FA: AtomicBool = AtomicBool::new(false);

struct Prof {
    expires: SystemTime,
    app_id: String, // チームの番号.アプリの ID
    dict: Dictionary,
}

fn fail(code: i32, msg: &str) -> ! {
    println!("RESULT=FAIL code={code} {msg}");
    exit(code)
}

fn secs(t: SystemTime) -> u64 {
    t.duration_since(UNIX_EPOCH).map(|d| d.as_secs()).unwrap_or(0)
}

/// プロファイル（署名つきの入れ物）の中の plist を読む
fn parse(raw: &[u8]) -> Option<Prof> {
    let find = |n: &[u8]| raw.windows(n.len()).position(|w| w == n);
    let (a, b) = (find(b"<?xml")?, find(b"</plist>")? + 8);
    let dict = Value::from_reader_xml(raw.get(a..b)?).ok()?.into_dictionary()?;
    let expires: SystemTime = dict.get("ExpirationDate")?.as_date()?.into();
    let app_id = dict
        .get("Entitlements")?
        .as_dictionary()?
        .get("application-identifier")?
        .as_string()?
        .to_string();
    Some(Prof { expires, app_id, dict })
}

/// 「TEAM.com.kdt.livecontainer.TEAM」のように、頭のチームの番号を外して対象かを見る
fn target_of(app_id: &str) -> Option<&'static str> {
    let id = app_id.split_once('.').map(|x| x.1).unwrap_or(app_id);
    TARGETS.iter().find(|(_, p)| is_target(id, p)).map(|(n, _)| *n)
}

fn is_target(id: &str, prefix: &str) -> bool {
    id.strip_prefix(prefix).is_some_and(|t| t.len() == 10 && !t.contains('.'))
}

/// 対象ごとに、期限がいちばん先のプロファイル
fn newest(all: &[Vec<u8>]) -> BTreeMap<&'static str, Prof> {
    let mut m: BTreeMap<&'static str, Prof> = BTreeMap::new();
    for p in all.iter().filter_map(|r| parse(r)) {
        if let Some(n) = target_of(&p.app_id) {
            if m.get(n).is_none_or(|o| p.expires > o.expires) {
                m.insert(n, p);
            }
        }
    }
    m
}

fn show(tag: &str, m: &BTreeMap<&'static str, Prof>) {
    for (n, _) in TARGETS {
        let v = m.get(n).map(|p| secs(p.expires).to_string()).unwrap_or("none".into());
        println!("{tag} {n} {v}");
    }
}

async fn misagent() -> Result<MisagentClient, String> {
    let mut mux = UsbmuxdConnection::default().await.map_err(|e| format!("Apple のサービスにつながらない: {e:?}"))?;
    let devs = mux.get_devices().await.map_err(|e| format!("iPhone の一覧を取れない: {e:?}"))?;
    let dev = devs.first().ok_or("iPhone が見つからない")?;
    let addr = UsbmuxdAddr::from_env_var().map_err(|e| format!("{e:?}"))?;
    let provider = dev.to_provider(addr, "iphone-renew");
    MisagentClient::connect(&provider).await.map_err(|e| format!("iPhone につながらない: {e:?}"))
}

/// iPhone の中のプロファイルを全部読む。スリープ中などで見えないことがあるので、60 秒まで待つ
async fn read_profiles() -> Vec<Vec<u8>> {
    let mut last = String::new();
    for _ in 0..12 {
        match misagent().await {
            Ok(mut c) => match c.copy_all().await {
                Ok(v) => return v,
                Err(e) => last = format!("期限を読めない: {e:?}"),
            },
            Err(e) => last = e,
        }
        tokio::time::sleep(Duration::from_secs(5)).await;
    }
    fail(9, &last)
}

fn saved_email() -> String {
    let p = std::env::var("APPDATA").unwrap_or_default() + "\\me.nabdev.iloader\\data.json";
    let v: serde_json::Value = std::fs::read_to_string(&p)
        .ok()
        .and_then(|s| serde_json::from_str(&s).ok())
        .unwrap_or_else(|| fail(3, "iloader の保存したログインが見つからない"));
    match v["ids"].as_array().map(|a| a.as_slice()) {
        Some([one]) => one.as_str().unwrap_or_default().to_lowercase(),
        Some(a) if a.len() > 1 => fail(3, "iloader に保存したログインが 2 つ以上ある"),
        _ => fail(3, "iloader の保存したログインが見つからない"),
    }
}

/// 入れてよいプロファイルか：権限が今のものと同じで、今のアプリを署名した証明書が入っていること
fn compatible(old: &Prof, new: &Prof) -> Result<(), String> {
    if old.app_id != new.app_id {
        return Err("アプリの ID が違う".into());
    }
    if old.dict.get("Entitlements") != new.dict.get("Entitlements") {
        return Err("権限が今のものと違う".into());
    }
    let certs = |p: &Prof| -> Vec<Value> {
        p.dict.get("DeveloperCertificates").and_then(|v| v.as_array()).cloned().unwrap_or_default()
    };
    let n = certs(new);
    if !certs(old).iter().any(|c| n.contains(c)) {
        return Err("署名に使った証明書が入っていない".into());
    }
    Ok(())
}

#[tokio::main]
async fn main() {
    rustls::crypto::ring::default_provider().install_default().ok();
    let _ = isideload::init();
    let args: Vec<String> = std::env::args().skip(1).collect();
    let wrong = args.iter().any(|a| a == "--wrong-anisette");

    let before = newest(&read_profiles().await);
    show("BEFORE", &before);
    match args.first().map(|s| s.as_str()) {
        Some("status") => {
            println!("RESULT=OK status");
            return;
        }
        Some("renew") => {}
        _ => fail(2, "使い方: iphone-renew status | renew"),
    }
    for (n, _) in TARGETS {
        if !before.contains_key(n) {
            fail(11, &format!("{n} のプロファイルが iPhone に無い（iloader で入れ直しが要る）"));
        }
    }

    let email = saved_email();
    let mask = |s: String| -> String {
        let s = s.replace(&email, "<mail>");
        s.lines().map(|l| l.trim()).filter(|l| !l.is_empty()).take(6).collect::<Vec<_>>().join(" / ").chars().take(500).collect()
    };
    let password = keyring::Entry::new("iloader", &email)
        .and_then(|e| e.get_password())
        .unwrap_or_else(|_| fail(3, "iloader の保存したログインを読めない"));

    let provider = RemoteV3AnisetteProvider::default_provider()
        .unwrap_or_else(|e| fail(5, &mask(format!("認証サーバーの準備: {e}"))))
        .set_serial_number("0".to_string())
        .set_storage(Box::new(KeyringStorage::new("iloader".to_string())))
        // iloader 2.4.8 と同じ名乗り
        .set_client_info_override(Some(AnisetteClientInfo {
            client_info: "<MacBookPro17,1> <Mac OS X;27.2.1;26B131> <com.apple.AuthKit/1 (com.apple.akd/1.0)>".to_string(),
            user_agent: "akd/1.0 CFNetwork/3896.200.61 Darwin/27.2.0".to_string(),
        }))
        .set_url(if wrong { "https://127.0.0.1:9" } else { ANISETTE });

    let tfa = |_: TwoFactorCallbackParams| async {
        ASKED_2FA.store(true, Ordering::SeqCst);
        Ok(TwoFactorCallbackResponse::Abort)
    };
    let login = AppleAccount::builder(&email).anisette_provider(provider).login(&password, tfa).await;
    drop(password);
    let mut account = login.unwrap_or_else(|e| {
        if ASKED_2FA.load(Ordering::SeqCst) {
            fail(4, "Apple が確認コードを求めた（iloader で Sign in をやり直す）")
        }
        fail(6, &mask(format!("ログインできない: {e}")))
    });
    println!("STEP login ok");

    let mut dev = DeveloperSession::from_account(&mut account)
        .await
        .unwrap_or_else(|e| fail(7, &mask(format!("開発者の窓口につながらない: {e}"))));
    let teams = dev.list_teams().await.unwrap_or_else(|e| fail(7, &mask(format!("チームを取れない: {e}"))));
    let team = teams.first().unwrap_or_else(|| fail(7, "チームが無い")).clone();
    let ids = dev.list_app_ids(&team, None).await.unwrap_or_else(|e| fail(7, &mask(format!("App ID の一覧を取れない: {e}"))));

    // 先に 2 つとも取って確かめ、そろってから入れる
    let mut fresh: Vec<(&str, Vec<u8>)> = Vec::new();
    for (n, prefix) in TARGETS {
        let id = ids
            .app_ids
            .iter()
            .find(|a| is_target(&a.identifier, prefix))
            .unwrap_or_else(|| fail(11, &format!("{n} の App ID が Apple 側に無い（iloader で入れ直しが要る）")));
        // Apple 側のアプリの登録（App ID）も 7 日で切れる。今と同じ設定をもう一度送ると、登録の期限が今から 7 日に延びる
        // （SideStore が毎回やっていること。LOG 2026-12-30）。設定の中身は変えない
        let old_id = id.expiration_date.map(|d| secs(d.into())).unwrap_or(0);
        let mut same = Dictionary::new();
        if let Some(v) = id.features.get(APP_GROUPS) {
            same.insert(APP_GROUPS.into(), v.clone());
        }
        dev.update_app_id(&team, id, same, None)
            .await
            .unwrap_or_else(|e| fail(8, &mask(format!("{n} の App ID を延ばせない: {e}"))));
        let new_id = dev
            .list_app_ids(&team, None)
            .await
            .ok()
            .and_then(|r| r.app_ids.into_iter().find(|a| a.app_id_id == id.app_id_id))
            .and_then(|a| a.expiration_date)
            .map(|d| secs(d.into()))
            .unwrap_or(0);
        println!("APPID {n} {old_id} {new_id}");
        if new_id <= old_id {
            fail(14, &format!("{n} の App ID の期限が延びていない"));
        }
        let p = dev
            .download_team_provisioning_profile(&team, id, None)
            .await
            .unwrap_or_else(|e| fail(8, &mask(format!("{n} の新しいプロファイルを取れない: {e}"))));
        let raw: Vec<u8> = p.encoded_profile.as_ref().to_vec();
        let new = parse(&raw).unwrap_or_else(|| fail(8, &format!("{n} の新しいプロファイルを読めない")));
        if let Err(e) = compatible(&before[n], &new) {
            fail(12, &format!("{n} は入れずに止めた: {e}"));
        }
        fresh.push((n, raw));
    }
    println!("STEP profiles ok");

    for (n, raw) in fresh {
        let mut c = misagent().await.unwrap_or_else(|e| fail(9, &e));
        c.install(raw).await.unwrap_or_else(|e| fail(10, &format!("{n} を iPhone に入れられない: {e:?}")));
        println!("STEP installed {n}");
    }

    // 本当に延びたかを、iPhone の中を読み直して確かめる
    let after = newest(&read_profiles().await);
    show("AFTER", &after);
    for (n, _) in TARGETS {
        match after.get(n) {
            Some(a) if a.expires > before[n].expires => {}
            _ => fail(13, &format!("{n} の期限が延びていない")),
        }
    }
    println!("RESULT=OK renewed");
}

#[cfg(test)]
mod tests {
    use super::*;

    fn raw(app: &str, day: u32, cert: &str) -> Vec<u8> {
        format!("xx<?xml version=\"1.0\"?><plist version=\"1.0\"><dict><key>ExpirationDate</key><date>2027-01-{day:02}T00:00:00Z</date><key>DeveloperCertificates</key><array><data>{cert}</data></array><key>Entitlements</key><dict><key>application-identifier</key><string>{app}</string></dict></dict></plist>yy").into_bytes()
    }
    const T: &str = "ABCDE12345";

    #[test]
    fn picks_newest_per_target() {
        let lc = format!("{T}.com.kdt.livecontainer.{T}");
        let w = format!("{T}.com.facebook.WebDriverAgentRunner.xctrunner.{T}");
        let m = newest(&[raw(&lc, 3, "QQ=="), raw(&lc, 6, "QQ=="), raw(&w, 5, "QQ=="), raw("X.other.app", 9, "QQ=="), vec![1, 2]]);
        assert_eq!(m.len(), 2);
        assert_eq!(m["LiveContainer"].expires, parse(&raw(&lc, 6, "QQ==")).unwrap().expires);
    }

    #[test]
    fn extension_is_not_target() {
        assert!(target_of(&format!("{T}.com.kdt.livecontainer.{T}.LiveProcess")).is_none());
        assert!(target_of(&format!("{T}.com.kdt.livecontainer.{T}")).is_some());
    }

    #[test]
    fn stops_on_other_cert_or_app() {
        let lc = format!("{T}.com.kdt.livecontainer.{T}");
        let p = |a: &str, c| parse(&raw(a, 6, c)).unwrap();
        assert!(compatible(&p(&lc, "QQ=="), &p(&lc, "QQ==")).is_ok());
        assert!(compatible(&p(&lc, "QQ=="), &p(&lc, "Qg==")).is_err());
        assert!(compatible(&p(&lc, "QQ=="), &p("X.y", "QQ==")).is_err());
    }
}
