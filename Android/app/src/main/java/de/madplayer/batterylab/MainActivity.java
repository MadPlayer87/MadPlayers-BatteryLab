package de.madplayer.batterylab;

import android.app.Activity;
import android.app.AlertDialog;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.view.View;
import android.widget.*;
import android.text.InputType;
import org.json.*;
import java.util.Locale;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public final class MainActivity extends Activity {
    final int bg=0xff101721,panel=0xff1d2835,fg=0xffe6edf6,muted=0xffa5b5c8,green=0xff57db9e,red=0xffff777b,amber=0xffffca66;
    Handler handler=new Handler(Looper.getMainLooper());ExecutorService executor=Executors.newSingleThreadExecutor();
    String address="",fingerprint="",username="battery",password="",lang="de";
    boolean visible=false,busy=false,commandBusy=false,remember=false;int generation=0;
    JSONObject latest=null; long receivedAt=0;
    final ExecutorService commands=Executors.newSingleThreadExecutor();
    Button cycleButton,chargeButton,dischargeButton,stopButton,clearButton,skipButton,espConnectButton,espDisconnectButton;
    TextView controlState,planState,deviceState,espDiagnostics,wifiReading;
    SignalView wifiSignal;
    JSONObject draftPlan=null;
    Button earlyButton;
    AlertDialog earlyDialog;
    TextView earlyNotice;
    String shownEarlyId="", dialogEarlyId="";
    boolean resumed=false;

    String binding(){return address+"|"+fingerprint+"|"+username;}
    void forgetLogin(){LoginVault.forget(getPreferences(0));remember=false;}

    Button updateButton; boolean updateBusy=false,lastKnownActive=false; long lastUpdateCheck=0; ReleaseUpdater.Release availableUpdate; ReleaseUpdater.Download downloadedUpdate;
    final ExecutorService updates=Executors.newSingleThreadExecutor();
    TextView status,volt,amp,ah,wh,power,eta,results; ChartView chart;
    String tr(String de,String en){return "en".equals(lang)?en:de;}
    int dp(float d){return (int)(d*getResources().getDisplayMetrics().density+.5f);}
    TextView text(String t,int size,int color){TextView v=new TextView(this);v.setText(t);v.setTextSize(size);v.setTextColor(color);return v;}
    LinearLayout stack(){LinearLayout l=new LinearLayout(this);l.setOrientation(LinearLayout.VERTICAL);return l;}
    GradientDrawable card(){GradientDrawable d=new GradientDrawable();d.setColor(panel);d.setCornerRadius(dp(10));d.setStroke(dp(1),0xff34465b);return d;}
    void gap(LinearLayout l){View x=new View(this);l.addView(x,new LinearLayout.LayoutParams(1,dp(9)));}
    TextView metric(LinearLayout row,String name,int color){LinearLayout c=stack();c.setPadding(dp(13),dp(10),dp(13),dp(10));c.setBackground(card());LinearLayout.LayoutParams p=new LinearLayout.LayoutParams(0,-2,1);p.setMargins(dp(4),dp(4),dp(4),dp(4));row.addView(c,p);c.addView(text(name,12,muted));TextView v=text("—",23,color);v.setTypeface(null,Typeface.BOLD);c.addView(v);return v;}
    LinearLayout row(LinearLayout l){LinearLayout r=new LinearLayout(this);l.addView(r,new LinearLayout.LayoutParams(-1,-2));return r;}
    @Override public void onCreate(Bundle b){super.onCreate(b);String id=getPreferences(0).getString("clientId","");if(id.isEmpty()){id=java.util.UUID.randomUUID().toString();getPreferences(0).edit().putString("clientId",id).apply();}PinnedClient.clientId=id;address=getPreferences(0).getString("address","");fingerprint=getPreferences(0).getString("fingerprint","");username=getPreferences(0).getString("username","battery");try{password=LoginVault.load(getPreferences(0),binding());remember=!password.isEmpty();}catch(Exception e){forgetLogin();}lang=getPreferences(0).getString("lang",Locale.getDefault().getLanguage().equals("de")?"de":"en");build();}
    void build(){ScrollView scroll=new ScrollView(this);scroll.setFillViewport(true);scroll.setBackgroundColor(bg);LinearLayout l=stack();l.setPadding(dp(14),dp(14),dp(14),dp(14));scroll.addView(l);if(android.os.Build.VERSION.SDK_INT>=30){getWindow().setDecorFitsSystemWindows(false);scroll.setClipToPadding(true);scroll.setOnApplyWindowInsetsListener((view,insets)->{android.graphics.Insets bars=insets.getInsets(android.view.WindowInsets.Type.systemBars()|android.view.WindowInsets.Type.displayCutout());view.setPadding(bars.left,bars.top,bars.right,bars.bottom);return insets;});}setContentView(scroll);scroll.requestApplyInsets();
        ImageView logo=new ImageView(this);logo.setImageResource(R.drawable.logo);logo.setScaleType(ImageView.ScaleType.FIT_CENTER);logo.setAdjustViewBounds(true);logo.setContentDescription("MadPlayer's Battery Lab");l.addView(logo,new LinearLayout.LayoutParams(-1,dp(116)));
        TextView name=text("MadPlayer's Battery Lab",22,fg);name.setTypeface(null,Typeface.BOLD);name.setGravity(android.view.Gravity.CENTER);l.addView(name);TextView version=text("Companion · 2.7.21",13,muted);version.setGravity(android.view.Gravity.CENTER);l.addView(version);gap(l);
        LinearLayout buttons=row(l);Button settings=new Button(this);settings.setText(tr("PC-Zugang","PC access"));buttons.addView(settings,new LinearLayout.LayoutParams(0,-2,1));settings.setOnClickListener(v->settings());Button language=new Button(this);language.setText("DE / EN");buttons.addView(language,new LinearLayout.LayoutParams(-2,-2));language.setOnClickListener(v->{lang=lang.equals("de")?"en":"de";getPreferences(0).edit().putString("lang",lang).apply();generation++;latest=null;build();});
        updateButton=new Button(this);l.addView(updateButton);updateButton.setOnClickListener(v->openUpdates());refreshUpdateButton();
        status=text(tr("Nicht verbunden – Verbindung einrichten","Not connected – configure connection"),15,amber);status.setPadding(dp(12),dp(12),dp(12),dp(12));status.setBackground(card());l.addView(status);gap(l);deviceState=text("—",14,fg);espDiagnostics=text("—",13,muted);LinearLayout diag=stack();diag.setBackground(card());diag.setPadding(dp(12),dp(10),dp(12),dp(10));diag.addView(text(tr("GERÄTEVERBINDUNG · ESP-STATUS","DEVICE CONNECTION · ESP STATUS"),13,green));diag.addView(deviceState);diag.addView(espDiagnostics);
        LinearLayout signalRow=row(diag);signalRow.setGravity(android.view.Gravity.CENTER_VERTICAL);wifiSignal=new SignalView();signalRow.addView(wifiSignal,new LinearLayout.LayoutParams(dp(62),dp(28)));wifiReading=text("—",14,muted);signalRow.addView(wifiReading,new LinearLayout.LayoutParams(0,-2,1));setWifi(null);
        diag.addView(text(tr("ESP-RGB-LED-Legende:","ESP RGB LED legend:"),12,muted));
        LinearLayout lr=row(diag);legendItem(lr,tr("Sync","Sync"),amber,0);legendItem(lr,tr("USB/Fehler","USB/fault"),red,1000);
        lr=row(diag);legendItem(lr,tr("Bereit","Ready"),green,0);legendItem(lr,tr("Verbunden","Connected"),green,500);
        l.addView(diag);gap(l);controls(l);gap(l);
        earlyButton=new Button(this);earlyButton.setText(tr("Entscheidung erforderlich – öffnen","Decision required – open"));earlyButton.setTextColor(amber);earlyButton.setVisibility(View.GONE);l.addView(earlyButton);earlyButton.setOnClickListener(v->showEarlyDecision());
        LinearLayout r=row(l);volt=metric(r,tr("Spannung","Voltage"),green);amp=metric(r,tr("Strom","Current"),red);r=row(l);ah=metric(r,tr("Phase Ah","Phase Ah"),fg);wh=metric(r,tr("Phase Wh","Phase Wh"),fg);r=row(l);power=metric(r,tr("Leistung","Power"),fg);eta=metric(r,tr("Geschätztes Ende","Estimated end"),fg);eta.setTextSize(15);gap(l);
        l.addView(text(tr("MESSKURVE · Spannung / |Strom|","CHART · Voltage / |Current|"),13,muted));chart=new ChartView();chart.setBackground(card());l.addView(chart,new LinearLayout.LayoutParams(-1,dp(245)));gap(l);
        l.addView(text(tr("ZYKLUSPROTOKOLL","CYCLE RESULTS"),13,muted));results=text("—",14,fg);results.setBackground(card());results.setPadding(dp(12),dp(12),dp(12),dp(12));l.addView(results);gap(l);l.addView(text(tr("HTTPS · Fernsteuerung nur nach PC-Freigabe. Gerät beaufsichtigen. STOPP am Handy ersetzt keinen Hardware-Not-Aus. Das Schließen der App beendet keinen Test.","HTTPS · Remote control requires PC authorization. Supervise the device. Phone STOP is not a hardware emergency stop. Closing the app does not stop a test."),12,muted));
    }
    void refreshUpdateButton(){if(updateButton==null)return;updateButton.setEnabled(!updateBusy);updateButton.setText(updateBusy?tr("Update wird geprüft …","Checking / downloading update …"):availableUpdate!=null?tr("Update verfügbar: ","Update available: ")+availableUpdate.version:tr("Nach Updates suchen","Check for updates"));}
    boolean testActiveForUpdate(){return commandBusy||lastKnownActive;}
    void checkUpdates(boolean manual){if(updateBusy||isDestroyed())return;updateBusy=true;refreshUpdateButton();updates.execute(()->{ReleaseUpdater.Release r=null;String error=null;try{r=ReleaseUpdater.check(getApplicationContext());}catch(Exception e){error=e.getMessage();}final ReleaseUpdater.Release found=r;final String err=error;handler.post(()->{if(isDestroyed())return;updateBusy=false;lastUpdateCheck=android.os.SystemClock.elapsedRealtime();if(err==null){availableUpdate=found;downloadedUpdate=null;}refreshUpdateButton();if(manual&&visible){if(err!=null)Toast.makeText(this,tr("Update-Prüfung fehlgeschlagen: ","Update check failed: ")+err,Toast.LENGTH_LONG).show();else if(found==null)Toast.makeText(this,tr("App ist aktuell","App is up to date"),Toast.LENGTH_SHORT).show();}});});}
    void openUpdates(){if(updateBusy)return;if(availableUpdate==null){checkUpdates(true);return;}if(testActiveForUpdate()){Toast.makeText(this,tr("Test zuerst sicher beenden.","Finish the test safely first."),Toast.LENGTH_LONG).show();return;}if(downloadedUpdate!=null){installUpdate();return;}
        new AlertDialog.Builder(this).setTitle(tr("Update verfügbar: ","Update available: ")+availableUpdate.version).setMessage(tr("Signierte APK von GitHub herunterladen und prüfen? Android fragt vor der Installation erneut. Während der Installation ist keine App-Überwachung möglich. Stelle vor Ort sicher, dass kein Test läuft.","Download and verify the signed APK from GitHub? Android asks again before installation. Monitoring is unavailable during installation. Verify locally that no test is running.")).setNegativeButton(tr("Später","Later"),null).setPositiveButton(tr("Herunterladen","Download"),(d,w)->{if(testActiveForUpdate())return;final ReleaseUpdater.Release r=availableUpdate;if(r==null||updateBusy)return;updateBusy=true;refreshUpdateButton();updates.execute(()->{ReleaseUpdater.Download result=null;String error=null;try{result=ReleaseUpdater.download(getApplicationContext(),r);}catch(Exception e){error=e.getMessage();}final ReleaseUpdater.Download f=result;final String err=error;handler.post(()->{if(isDestroyed())return;updateBusy=false;downloadedUpdate=f;refreshUpdateButton();if(visible){if(f==null)Toast.makeText(this,tr("Update fehlgeschlagen: ","Update failed: ")+err,Toast.LENGTH_LONG).show();else installUpdate();}});});}).show();
    }
    void installUpdate(){if(updateBusy||downloadedUpdate==null||testActiveForUpdate()||!visible)return;
        if(!getPackageManager().canRequestPackageInstalls()){new AlertDialog.Builder(this).setTitle(tr("Installation erlauben","Allow installation")).setMessage(tr("Android benötigt die Freigabe für diese App. Aktiviere sie in den Systemeinstellungen und tippe danach erneut auf Updates.","Android requires permission for this app. Enable it in system settings, then tap Updates again.")).setNegativeButton(tr("Abbrechen","Cancel"),null).setPositiveButton(tr("Einstellungen","Settings"),(d,w)->{try{startActivity(new android.content.Intent(android.provider.Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,android.net.Uri.parse("package:"+getPackageName())));}catch(Exception e){Toast.makeText(this,e.toString(),Toast.LENGTH_LONG).show();}}).show();return;}
        final ReleaseUpdater.Download f=downloadedUpdate;updateBusy=true;refreshUpdateButton();updates.execute(()->{String error=null;try{ReleaseUpdater.verify(getApplicationContext(),f);}catch(Exception e){error=e.getMessage();}final String err=error;handler.post(()->{if(isDestroyed())return;updateBusy=false;refreshUpdateButton();if(err!=null){downloadedUpdate=null;if(visible)Toast.makeText(this,err,Toast.LENGTH_LONG).show();return;}if(!visible||testActiveForUpdate())return;try{startActivity(ReleaseUpdater.installer(this));}catch(Exception e){Toast.makeText(this,e.toString(),Toast.LENGTH_LONG).show();}});});
    }
    EditText field(LinearLayout layout,String label,String initial,boolean secret){layout.addView(text(label,13,muted));EditText e=new EditText(this);e.setSingleLine(true);e.setText(initial);e.setTextColor(fg);e.setInputType(secret?InputType.TYPE_CLASS_TEXT|InputType.TYPE_TEXT_VARIATION_PASSWORD:InputType.TYPE_CLASS_TEXT|InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS);layout.addView(e);return e;}
    void settings(){
        LinearLayout l=stack();l.setPadding(dp(20),dp(10),dp(20),0);
        l.addView(text(tr("Am PC App-Einstellungen öffnen, Zugang starten und Adresse, Benutzer sowie SHA-256-Fingerabdruck übernehmen.","Open App settings on the PC, start access and copy address, username and SHA-256 fingerprint."),14,fg));
        EditText ip=field(l,tr("PC-IP (nicht ESP32)","PC IP (not ESP32)"),address,false);
        EditText fp=field(l,"SHA-256",fingerprint,false);
        EditText user=field(l,tr("Benutzername","Username"),username,false);
        String known=password;if(known.isEmpty()&&remember)try{known=LoginVault.load(getPreferences(0),binding());}catch(Exception e){forgetLogin();}
        EditText pw=field(l,tr("Passwort","Password"),known,true);
        CheckBox show=new CheckBox(this);show.setText(tr("Passwort anzeigen","Show password"));l.addView(show);show.setOnCheckedChangeListener((b,on)->{pw.setTransformationMethod(on?android.text.method.HideReturnsTransformationMethod.getInstance():android.text.method.PasswordTransformationMethod.getInstance());pw.setSelection(pw.length());});
        CheckBox save=new CheckBox(this);save.setText(tr("Passwort verschlüsselt merken","Remember password securely"));save.setChecked(remember);l.addView(save);
        Button forget=new Button(this);forget.setText(tr("Gespeicherten Zugang löschen","Forget saved login"));l.addView(forget);forget.setOnClickListener(v->{generation++;forgetLogin();password="";pw.setText("");save.setChecked(false);clear(tr("Getrennt","Disconnected"));});
        ScrollView sv=new ScrollView(this);sv.addView(l);
        AlertDialog d=new AlertDialog.Builder(this).setTitle(tr("App-Verbindung","App connection")).setView(sv).setNegativeButton(tr("Abbrechen","Cancel"),null).setNeutralButton(tr("Trennen","Disconnect"),(a,b)->{generation++;password="";clear(tr("Getrennt","Disconnected"));}).setPositiveButton(tr("Verbinden","Connect"),null).create();
        d.setOnShowListener(v->{if(d.getWindow()!=null)d.getWindow().addFlags(android.view.WindowManager.LayoutParams.FLAG_SECURE);d.getButton(-1).setOnClickListener(x->{try{
            String a=PinnedClient.host(ip.getText().toString()),f=PinnedClient.pin(fp.getText().toString()),u=user.getText().toString(),p=pw.getText().toString();PinnedClient.validateLogin(u,p);
            generation++;address=a;fingerprint=f;username=u;password=p;remember=save.isChecked();draftPlan=null;
            getPreferences(0).edit().putString("address",a).putString("fingerprint",f).putString("username",u).apply();
            if(remember){try{LoginVault.save(getPreferences(0),p,binding());}catch(Exception e){forgetLogin();Toast.makeText(this,tr("Passwort konnte nicht gespeichert werden","Password could not be saved"),Toast.LENGTH_LONG).show();}}else forgetLogin();
            pw.setText("");clear(tr("Verbinde verschlüsselt…","Connecting securely…"));d.dismiss();poll();
        }catch(Exception e){Toast.makeText(this,e.getMessage(),Toast.LENGTH_LONG).show();}});});d.show();
    }
    Button controlButton(LinearLayout r,String label,Runnable task){Button b=new Button(this);b.setText(label);r.addView(b,new LinearLayout.LayoutParams(0,-2,1));b.setOnClickListener(v->task.run());return b;}
    void controls(LinearLayout l){
        l.addView(text(tr("FERNSTEUERUNG","REMOTE CONTROL"),13,muted));
        controlState=text(tr("Keine PC-Freigabe / keine aktuellen Daten","No PC authorization / no current data"),13,amber);l.addView(controlState);
        planState=text("—",12,muted);l.addView(planState);
        LinearLayout r=row(l);espConnectButton=controlButton(r,tr("Verbinden","Connect"),()->deviceDialog());espDisconnectButton=controlButton(r,tr("Trennen","Disconnect"),()->confirmAction("disconnect",tr("Geräteverbindung trennen? Laufende Tests zuerst mit STOPP beenden.","Disconnect device? Stop any running test first.")));
        r=row(l);cycleButton=controlButton(r,tr("Zyklus","Cycle"),()->startDialog("cycle"));chargeButton=controlButton(r,tr("Laden","Charge"),()->startDialog("charge"));dischargeButton=controlButton(r,tr("Entladen","Discharge"),()->startDialog("discharge"));
        r=row(l);stopButton=controlButton(r,"STOPP",()->confirmAction("stop",tr("STOPP anfordern? Stillstand anschließend am Gerät prüfen.","Request STOP? Verify idle state at the device afterward.")));stopButton.setTextColor(red);clearButton=controlButton(r,"CLEAR",()->confirmAction("clear",tr("Gerätezähler zurücksetzen? Vorherige Ergebnisse werden archiviert.","Reset device counters? Previous results are archived.")));skipButton=controlButton(r,tr("Pause Ende","Skip rest"),()->confirmAction("skip",tr("Ruhepause beenden und nächste Phase starten? Zellzustand geprüft?","End rest and begin next phase? Cell condition checked?")));
        updateControls();
    }
    boolean current(){return visible&&latest!=null&&android.os.SystemClock.elapsedRealtime()-receivedAt<6000&&latest.optBoolean("Control")&&!latest.optString("Token").isEmpty()&&!commandBusy;}
    void updateControls(){if(cycleButton==null)return;boolean active=current();espConnectButton.setEnabled(active&&(latest.optBoolean("CanSelect")||latest.optBoolean("CanConnect")));espDisconnectButton.setEnabled(active&&latest.optBoolean("CanDisconnect"));boolean start=active&&latest.optBoolean("CanStart");cycleButton.setEnabled(start);chargeButton.setEnabled(start);dischargeButton.setEnabled(start);stopButton.setEnabled(active&&latest.optBoolean("CanStop"));clearButton.setEnabled(active&&latest.optBoolean("CanClear"));skipButton.setEnabled(active&&latest.optBoolean("CanSkip"));
        syncEarlyDecision();
        controlState.setText(commandBusy?tr("Befehl gesendet – Status prüfen…","Command sent – check status…"):latest==null?tr("Keine aktuellen Daten","No current data"):latest.optBoolean("Control")?(latest.optBoolean("Connected")?tr("PC-Fernsteuerung freigegeben","PC remote control enabled"):tr("Fernsteuerung freigegeben · Gerät auswählen","Remote control enabled · select device")):tr("Nur Anzeige – Fernsteuerung am PC aktivieren","Monitoring only – enable remote control on PC"));
        controlState.setTextColor(active?green:amber);
        JSONObject p=latest==null?null:latest.optJSONObject("Plan");
        planState.setText(p==null||p.optInt("Cycles",0)<1?"—":tr("Letzter/aktiver Plan: ","Last/active plan: ")+num(p.optDouble("ChargeA"),1)+" A / "+num(p.optDouble("ChargeV"),2)+" V ↑ · "+num(p.optDouble("DischargeA"),1)+" A / "+num(p.optDouble("DischargeV"),2)+" V ↓ · "+p.optInt("Cycles")+" ×");
    }
    boolean snapshotFresh(){return visible&&latest!=null&&android.os.SystemClock.elapsedRealtime()-receivedAt<6000;}
    String pendingEarlyId(){JSONObject d=snapshotFresh()?latest.optJSONObject("EarlyStop"):null;return d==null?"":d.optString("DecisionAt","");}
    boolean canReviewEarly(String id){return current()&&!id.isEmpty()&&id.equals(pendingEarlyId())&&latest.optBoolean("CanReviewEarly");}
    void closeEarlyDialog(){AlertDialog d=earlyDialog;earlyDialog=null;earlyNotice=null;dialogEarlyId="";if(d!=null)d.dismiss();}
    void syncEarlyDecision(){if(earlyButton==null)return;String id=pendingEarlyId();earlyButton.setVisibility(id.isEmpty()?View.GONE:View.VISIBLE);earlyButton.setEnabled(!id.isEmpty()&&!commandBusy&&resumed);
        if(id.isEmpty()||!resumed||commandBusy){closeEarlyDialog();if(id.isEmpty()&&!commandBusy)shownEarlyId="";return;}
        if(earlyDialog!=null&&!id.equals(dialogEarlyId))closeEarlyDialog();
        if(earlyDialog!=null){boolean ok=canReviewEarly(id);earlyDialog.getButton(AlertDialog.BUTTON_POSITIVE).setEnabled(ok);earlyDialog.getButton(AlertDialog.BUTTON_NEGATIVE).setEnabled(ok);earlyNotice.setText(ok?tr("Vor Ort prüfen. Nur unter Aufsicht fortsetzen.","Check locally. Continue only under supervision."):tr("Nur Anzeige: Freigabe und frischer bestätigter Stillstand am PC erforderlich.","Monitoring only: PC permission and fresh confirmed idle required."));return;}
        if(!id.equals(shownEarlyId)){shownEarlyId=id;showEarlyDecision();}
    }
    void showEarlyDecision(){String id=pendingEarlyId();if(id.isEmpty()||!resumed||commandBusy||earlyDialog!=null)return;JSONObject e=latest.optJSONObject("EarlyStop");if(e==null)return;shownEarlyId=id;dialogEarlyId=id;
        LinearLayout l=stack();l.setPadding(dp(20),dp(10),dp(20),dp(10));
        l.addView(text(tr("Der YPSDZ hat die erste Ladephase nahe der Ladeschlussspannung beendet. Das reguläre Ladeende per Endstrom wurde nicht bestätigt.","The YPSDZ stopped the initial charge near the voltage limit. Normal end-current completion was not confirmed."),15,fg));gap(l);
        l.addView(text(tr("Spitzenspannung: ","Peak voltage: ")+num(e.optDouble("PeakV"),3)+" V / "+num(e.optDouble("TargetV"),2)+" V",16,green));
        l.addView(text(tr("Spitzenstrom: ","Peak current: ")+num(e.optDouble("PeakA"),2)+" A / "+num(e.optDouble("TargetA"),1)+" A",16,fg));
        l.addView(text(tr("Endstrom: ","End current: ")+num(e.optDouble("EndA"),1)+" A",15,fg));gap(l);
        if(e.optDouble("PeakV")>e.optDouble("TargetV")+.020001)l.addView(text(tr("WARNUNG: Spannungsgrenze überschritten! Ladegerät, Messung und Zelle prüfen.","WARNING: Voltage limit exceeded! Check tester, measurement and cell."),15,red));
        l.addView(text(tr("Die Zelle könnte bereits voll sein. Auch Zellwiderstand, Kontaktprobleme oder ein Gerätefehler sind möglich. Vollladung nicht nachgewiesen. Mit Ruhepause und anschließend Entladen fortfahren?","The cell may already be full. Cell resistance, poor contacts or device faults are also possible. Full charge is not established. Continue with rest, then discharge?"),15,fg));gap(l);
        earlyNotice=text("",14,amber);l.addView(earlyNotice);ScrollView sv=new ScrollView(this);sv.setBackgroundColor(panel);sv.addView(l);
        AlertDialog d=new AlertDialog.Builder(this).setTitle(tr("Ladeende ohne bestätigten Endstrom","Charge stopped without confirmed end current")).setView(sv).setPositiveButton(tr("Fortsetzen","Continue"),null).setNegativeButton(tr("Abbrechen","Abort"),null).setNeutralButton(tr("Später","Later"),null).create();earlyDialog=d;
        d.setOnDismissListener(x->{if(earlyDialog==d){earlyDialog=null;earlyNotice=null;dialogEarlyId="";}});
        d.setOnShowListener(x->{d.getButton(AlertDialog.BUTTON_POSITIVE).setOnClickListener(v->answerEarly(id,true));d.getButton(AlertDialog.BUTTON_NEGATIVE).setOnClickListener(v->answerEarly(id,false));syncEarlyDecision();});d.show();
    }
    void answerEarly(String id,boolean proceed){if(!canReviewEarly(id)){Toast.makeText(this,tr("Entscheidung nicht mehr verfügbar. PC-Status prüfen.","Decision no longer available. Check PC status."),Toast.LENGTH_LONG).show();return;}String token=latest.optString("Token");closeEarlyDialog();sendCommand(proceed?"early_continue":"early_abort",token,"",null,false,"",id);}
    void confirmAction(String action,String message){if(!current())return;String token=latest.optString("Token");int g=generation;new AlertDialog.Builder(this).setTitle(action.equals("stop")?"STOPP":action.equals("clear")?"CLEAR":action.equals("connect")?tr("Gerät verbinden","Connect device"):action.equals("disconnect")?tr("Trennen","Disconnect"):tr("Ruhepause","Rest")).setMessage(message).setNegativeButton(tr("Abbrechen","Cancel"),null).setPositiveButton(tr("Bestätigen","Confirm"),(d,w)->{if(g!=generation)return;sendCommand(action,token,"",null,false);}).show();}
    void renderDevice(JSONObject j){
        setWifi(null);
        if(!j.optBoolean("Connected")){deviceState.setText(tr("Kein Gerät verbunden","No device connected"));espDiagnostics.setText("—");return;}
        String kind=j.optString("ConnectionKind",""),ip=j.optString("ConnectionAddress",""),name=j.optString("DeviceName","");
        deviceState.setText(kind+(name.isEmpty()?"":" · "+name)+(ip.isEmpty()?"":"\n"+ip));
        JSONObject e=j.optJSONObject("ESPStatus");
        if(!kind.equals("ESP32")){espDiagnostics.setText(tr("Keine ESP32-Diagnose für diesen Modus","No ESP32 diagnostics for this mode"));return;}
        if(e==null){espDiagnostics.setText(tr("ESP-Status wartet auf aktuelle Daten · Firmware unbekannt","ESP status waiting for fresh data · firmware unknown"));return;}
        String link=e.optString("Link","");setWifi(e);
        espDiagnostics.setText(e.optString("State")+" · "+link+"\n"+j.optString("ESPDiagnostics","—"));
    }
    void setWifi(JSONObject e){
        if(wifiSignal==null||wifiReading==null)return;
        String link=e==null?"":e.optString("Link","");
        int r=e==null?0:e.optInt("RSSI",0);
        boolean detailed=e!=null&&e.optBoolean("Detailed");
        int n=WifiSignal.bars(link,detailed,e!=null&&e.optBoolean("HasRSSI"),r);
        boolean lan=detailed&&"LAN".equals(link);
        int col=n>=3?green:n==2?amber:n==1?red:muted;
        wifiSignal.setVisibility(lan?View.GONE:View.VISIBLE);
        wifiSignal.set(n,col);
        wifiReading.setText(lan?"LAN / PoE":tr("WLAN ","Wi-Fi ")+(n>0?r+" dBm · "+(n>=3?tr("Gut","Good"):n==2?tr("Mittel","Fair"):tr("Schwach","Weak")):"— dBm"));
        wifiReading.setTextColor(col);
    }
    void legendItem(LinearLayout row,String label,int color,int period){
        LinearLayout item=new LinearLayout(this);item.setGravity(android.view.Gravity.CENTER_VERTICAL);row.addView(item,new LinearLayout.LayoutParams(0,dp(26),1));
        View lamp=new View(this){final Paint p=new Paint(Paint.ANTI_ALIAS_FLAG);@Override protected void onDraw(Canvas c){boolean on=period==0||android.os.SystemClock.elapsedRealtime()%period<period/2;p.setColor(on?color:0xff37404a);c.drawRect(0,0,getWidth(),getHeight(),p);if(period>0&&visible&&isShown())postInvalidateDelayed(125);}@Override protected void onWindowVisibilityChanged(int v){super.onWindowVisibilityChanged(v);invalidate();}};
        lamp.setImportantForAccessibility(View.IMPORTANT_FOR_ACCESSIBILITY_NO);item.addView(lamp,new LinearLayout.LayoutParams(dp(9),dp(9)));TextView t=text("  "+label,12,color);item.addView(t,new LinearLayout.LayoutParams(0,-2,1));
    }
    final class SignalView extends View {
        final Paint p=new Paint(Paint.ANTI_ALIAS_FLAG);int bars=0,color=muted;
        SignalView(){super(MainActivity.this);setImportantForAccessibility(View.IMPORTANT_FOR_ACCESSIBILITY_NO);}
        void set(int count,int col){bars=count;color=col;invalidate();}
        @Override protected void onDraw(Canvas c){super.onDraw(c);p.setColor(color);p.setStrokeWidth(dp(1.6f));p.setStyle(Paint.Style.STROKE);for(int radius:new int[]{6,12,18}){float cx=dp(14),cy=dp(20),r=dp(radius);c.drawArc(cx-r,cy-r,cx+r,cy+r,225,90,false,p);}p.setStyle(Paint.Style.FILL);c.drawCircle(dp(14),dp(20),dp(1.7f),p);for(int i=0;i<4;i++){p.setColor(i<bars?color:0xff3d4a59);float x=dp(28+i*7),h=dp(5+i*5);c.drawRect(x,dp(23)-h,x+dp(5),dp(23),p);}}
    }
    void setChoices(Spinner spinner,java.util.List<String> values){
        ArrayAdapter<String> adapter=new ArrayAdapter<String>(this,android.R.layout.simple_spinner_item,values){
            @Override public View getView(int pos,View view,android.view.ViewGroup parent){TextView t=(TextView)super.getView(pos,view,parent);t.setSingleLine(false);t.setMaxLines(3);t.setEllipsize(null);return t;}
            @Override public View getDropDownView(int pos,View view,android.view.ViewGroup parent){TextView t=(TextView)super.getDropDownView(pos,view,parent);t.setSingleLine(false);t.setMaxLines(3);t.setEllipsize(null);return t;}
        };adapter.setDropDownViewResource(android.R.layout.simple_spinner_dropdown_item);spinner.setAdapter(adapter);
    }
    void deviceDialog(){
        if(!current())return;final int g=generation;final String token=latest.optString("Token"),savedTarget=latest.optString("TargetAddress","");
        if(!latest.optBoolean("CanSelect")){if(latest.optBoolean("CanConnect"))confirmAction("connect",tr("Zuletzt eingerichteten ESP32 verbinden?","Connect last configured ESP32?"));return;}
        LinearLayout l=stack();l.setPadding(dp(18),dp(10),dp(18),dp(10));
        l.addView(text(tr("Geräte werden am PC gesucht und verbunden. Kein automatischer Teststart.","Devices are discovered and connected by the PC. No automatic test start."),14,muted));
        Spinner mode=new Spinner(this);l.addView(mode);setChoices(mode,java.util.Arrays.asList("ESP32-S3 · "+tr("automatisch","automatic"),"USB / COM · "+tr("direkt am PC","direct to PC"),"TCP Monitor · "+tr("manuell","manual"),"TCP Watchdog · "+tr("ältere Bridge","legacy bridge"),"ESP32-S3 · IP "+tr("manuell","manual")));
        Button scan=new Button(this);scan.setText(tr("Suchen","Search"));l.addView(scan);
        TextView hint=text(tr("Suchen am PC …","Search on PC …"),13,muted);l.addView(hint);
        Spinner devices=new Spinner(this);l.addView(devices);
        final java.util.List<String> espNames=new java.util.ArrayList<>(),espIPs=new java.util.ArrayList<>(),usbPorts=new java.util.ArrayList<>();
        final java.util.List<Boolean> espConfigured=new java.util.ArrayList<>();
        EditText ip=new EditText(this);ip.setSingleLine(true);ip.setInputType(InputType.TYPE_CLASS_TEXT|InputType.TYPE_TEXT_VARIATION_URI);ip.setHint(tr("IP-Adresse (Port 5000)","IP address (port 5000)"));ip.setText(savedTarget);l.addView(ip);
        TextView note=text(tr("Der ESP32-Code bleibt am PC. Den ESP32 einmal in Windows auswählen und den Code dort eingeben oder speichern. TCP Monitor und ältere Watchdog-Bridge: nur Anzeige und STOPP per App.","ESP32 credentials stay on the PC. Select the ESP32 in Windows and enter or save the code there. TCP monitor and legacy watchdog: monitoring and STOP only via app."),13,amber);l.addView(note);
        Runnable refresh=()->{int m=mode.getSelectedItemPosition();boolean listed=m==0||m==1;devices.setVisibility(listed?View.VISIBLE:View.GONE);scan.setVisibility(listed?View.VISIBLE:View.GONE);ip.setVisibility(listed?View.GONE:View.VISIBLE);if(listed)setChoices(devices,m==0?espNames:usbPorts);};
        mode.setOnItemSelectedListener(new AdapterView.OnItemSelectedListener(){public void onItemSelected(AdapterView<?> parent,View v,int pos,long id){refresh.run();}public void onNothingSelected(AdapterView<?> parent){}});
        ScrollView sv=new ScrollView(this);sv.addView(l);AlertDialog d=new AlertDialog.Builder(this).setTitle(tr("Geräteverbindung","Device connection")).setView(sv).setNegativeButton(tr("Abbrechen","Cancel"),null).setPositiveButton(tr("Verbinden","Connect"),null).create();
        Runnable search=()->{if(!current()||g!=generation)return;scan.setEnabled(false);d.getButton(AlertDialog.BUTTON_POSITIVE).setEnabled(false);hint.setText(tr("Suche läuft am PC …","Searching on PC …"));final String a=address,f=fingerprint,u=username,p=password;commands.execute(()->{try{JSONObject found=new JSONObject(PinnedClient.devices(a,f,u,p));handler.post(()->{if(!d.isShowing()||g!=generation)return;espNames.clear();espIPs.clear();espConfigured.clear();usbPorts.clear();JSONArray es=found.optJSONArray("Devices"),us=found.optJSONArray("Ports");if(es!=null)for(int i=0;i<es.length();i++){JSONObject x=es.optJSONObject(i);if(x==null)continue;String addr=x.optString("Address");espIPs.add(addr);espConfigured.add(x.optBoolean("Configured"));String n=x.optString("Name","");String state=x.optString("State","");espNames.add((n.isEmpty()?"ESP32":n)+" · "+addr.replace(":5000","")+"\n"+(state.equals("UNVERIFIED")?tr("Letzte bekannte IP","Last known IP"):state)+" · "+(x.optBoolean("Configured")?tr("PC-Code vorhanden","PC code available"):tr("Am PC einrichten","Set up on PC")));}if(!savedTarget.isEmpty()&&!espIPs.contains(savedTarget)){espIPs.add(savedTarget);espConfigured.add(latest!=null&&latest.optBoolean("ESPConfigured"));espNames.add(savedTarget+" · "+tr("zuletzt verwendet (ungeprüft)","last used (unverified)"));}if(us!=null)for(int i=0;i<us.length();i++)usbPorts.add(us.optString(i));hint.setText(espIPs.size()+" ESP32 · "+usbPorts.size()+" USB / COM");scan.setEnabled(true);d.getButton(AlertDialog.BUTTON_POSITIVE).setEnabled(true);refresh.run();if(mode.getSelectedItemPosition()==0&&espIPs.contains(savedTarget))devices.setSelection(espIPs.indexOf(savedTarget));});}catch(Exception e){handler.post(()->{if(d.isShowing()){scan.setEnabled(true);d.getButton(AlertDialog.BUTTON_POSITIVE).setEnabled(true);hint.setText(tr("Suche nicht verfügbar · ","Search unavailable · ")+e.getMessage());}});}});};
        scan.setOnClickListener(v->search.run());
        d.setOnShowListener(v->{refresh.run();d.getButton(AlertDialog.BUTTON_POSITIVE).setOnClickListener(b->{try{if(g!=generation||!current()||!latest.optBoolean("CanSelect")||!token.equals(latest.optString("Token")))throw new IllegalStateException(tr("Status geändert. Dialog neu öffnen.","Status changed. Reopen dialog."));int m=mode.getSelectedItemPosition(),i=devices.getSelectedItemPosition();String target=m==0?(i>=0&&i<espIPs.size()?espIPs.get(i):""):m==1?(i>=0&&i<usbPorts.size()?usbPorts.get(i):""):ip.getText().toString().trim();if(target.isEmpty())throw new IllegalArgumentException(tr("Gerät oder IP auswählen","Select device or IP"));if(m==0&&(i<0||i>=espConfigured.size()||!espConfigured.get(i)))throw new IllegalArgumentException(tr("ESP32 zuerst am PC auswählen und den Code dort eingeben.","Select the ESP32 and enter its code on the PC first."));String[] modes={"esp","usb","monitor","watchdog","manual"};d.dismiss();sendCommand("connect",token,modes[m],null,false,target);}catch(Exception ex){Toast.makeText(this,ex.getMessage(),Toast.LENGTH_LONG).show();}});search.run();});d.show();
    }
    void applyPreset(EditText[] fields,String[] values){for(int i=0;i<fields.length;i++)fields[i].setText(values[i]);}
    void startDialog(String mode){if(!current()||!latest.optBoolean("CanStart"))return;String token=latest.optString("Token");int g=generation;
        LinearLayout l=stack();l.setPadding(dp(20),dp(8),dp(20),dp(8));
        l.addView(text(tr("Zelltyp, Grenzwerte, Verkabelung und unabhängige Schutzabschaltung vor Ort prüfen. Gerät beaufsichtigen. Keine Änderung während eines Tests.","Check cell, limits, wiring and independent protective cutoff on site. Supervise the device. No changes during a test."),14,amber));
        String[] keys=PlanPresets.KEYS;
        String[] labels={tr("Ladestrom (A)","Charge current (A)"),tr("Ladeschluss (V)","Charge cutoff (V)"),tr("Endstrom (A)","End current (A)"),tr("Entladestrom (A)","Discharge current (A)"),tr("Entladeschluss (V)","Discharge cutoff (V)"),tr("Ruhepause (min)","Rest (min)"),tr("Entladezyklen","Discharge cycles"),tr("Max. Phase (h)","Max phase (h)")};
        JSONObject previous=draftPlan!=null?draftPlan:latest.optJSONObject("Plan");
        String[] defaults=PlanPresets.standard(), initial=defaults.clone();
        if(previous!=null){String[] candidate=new String[keys.length];for(int i=0;i<keys.length;i++)candidate[i]=previous.optString(keys[i],"");if(PlanPresets.complete(candidate))initial=candidate;}
        l.addView(text(tr("Vorlagen · LiFePO₄ Einzelzelle","Presets · single LiFePO₄ cell"),13,green));
        LinearLayout presetRow=row(l);EditText[] fields=new EditText[keys.length];
        controlButton(presetRow,tr("Standard 50 A","Standard 50 A"),()->applyPreset(fields,PlanPresets.standard()));
        controlButton(presetRow,tr("Schonend 5 A","Gentle 5 A"),()->applyPreset(fields,PlanPresets.gentle()));
        l.addView(text(tr("50 A nur bei geeigneter Zelle und Verkabelung. Werte sind frei editierbar; Auswahl über ▼.","50 A only for a suitable cell and wiring. Edit values or select via ▼."),12,muted));
        for(int i=0;i<keys.length;i++){
            final int idx=i;l.addView(text(labels[i],13,muted));LinearLayout rr=row(l);EditText e=new EditText(this);e.setSingleLine(true);e.setTextColor(fg);
            e.setInputType(InputType.TYPE_CLASS_NUMBER|(i==6?0:InputType.TYPE_NUMBER_FLAG_DECIMAL));
            e.setKeyListener(android.text.method.DigitsKeyListener.getInstance(i==6?"0123456789":"0123456789.,"));e.setRawInputType(InputType.TYPE_CLASS_NUMBER|(i==6?0:InputType.TYPE_NUMBER_FLAG_DECIMAL));e.setText(initial[i]);fields[i]=e;
            rr.addView(e,new LinearLayout.LayoutParams(0,-2,1));Button pick=new Button(this);pick.setText("▼");pick.setContentDescription(labels[i]);rr.addView(pick,new LinearLayout.LayoutParams(dp(54),-2));
            pick.setOnClickListener(v->{String[] choices=PlanPresets.options(idx);new AlertDialog.Builder(this).setTitle(labels[idx]).setItems(choices,(dialog,which)->fields[idx].setText(choices[which])).setNegativeButton(tr("Abbrechen","Cancel"),null).show();});
        }
        CheckBox clearBefore=new CheckBox(this);clearBefore.setText(tr("CLEAR vor Start (echter Gerätebefehl)","CLEAR before start (actual device command)"));l.addView(clearBefore);
        CheckBox approval=new CheckBox(this);approval.setText(tr("Ich habe Zelle und Schutz vor Ort geprüft.","I checked the cell and protection on site."));l.addView(approval);
        ScrollView sv=new ScrollView(this);sv.addView(l);AlertDialog d=new AlertDialog.Builder(this).setTitle(mode.equals("cycle")?tr("Zyklus starten","Start cycle"):mode.equals("charge")?tr("Nur laden","Charge only"):tr("Nur entladen","Discharge only")).setView(sv).setNegativeButton(tr("Abbrechen","Cancel"),null).setPositiveButton(tr("Starten","Start"),null).create();d.setOnShowListener(v->d.getButton(-1).setOnClickListener(x->{try{
            if(g!=generation||!current()||!latest.optBoolean("CanStart")||!token.equals(latest.optString("Token")))throw new IllegalStateException(tr("Verbindung aktualisieren","Refresh connection"));if(!approval.isChecked())throw new IllegalArgumentException(tr("Sicherheitsfreigabe bestätigen","Confirm safety approval"));
            JSONObject p=new JSONObject();for(int i=0;i<keys.length;i++){String value=fields[i].getText().toString().trim().replace(',','.');if(i==6)p.put(keys[i],Integer.parseInt(value));else{double n=Double.parseDouble(value);if(!Double.isFinite(n))throw new IllegalArgumentException("Invalid number");p.put(keys[i],n);}}
            if(p.optDouble("ChargeA")<=0||p.optDouble("EndA")<=0||p.optDouble("EndA")>=p.optDouble("ChargeA")||p.optDouble("DischargeA")<=0||p.optDouble("ChargeV")<=p.optDouble("DischargeV")||p.optDouble("DischargeV")<=0||p.optInt("Cycles")<1||p.optInt("Cycles")>20||p.optDouble("RestMin")<0||p.optDouble("RestMin")>120||p.optDouble("MaxHours")<.1||p.optDouble("MaxHours")>168)throw new IllegalArgumentException(tr("Grenzwerte prüfen","Check limits"));
            draftPlan=p;d.dismiss();sendCommand("start",token,mode,p,clearBefore.isChecked());
        }catch(Exception e){Toast.makeText(this,e.getMessage(),Toast.LENGTH_LONG).show();}}));d.show();
    }
    void sendCommand(String action,String token,String mode,JSONObject plan,boolean clearBefore){sendCommand(action,token,mode,plan,clearBefore,"");}
    void sendCommand(String action,String token,String mode,JSONObject plan,boolean clearBefore,String target){sendCommand(action,token,mode,plan,clearBefore,target,"");}
    void sendCommand(String action,String token,String mode,JSONObject plan,boolean clearBefore,String target,String decisionAt){
        if(!current()||!token.equals(latest.optString("Token"))){Toast.makeText(this,tr("Freigabe abgelaufen. Daten aktualisieren und neu bestätigen.","Authorization expired. Refresh and confirm again."),Toast.LENGTH_LONG).show();return;}
        try{JSONObject body=new JSONObject().put("Action",action).put("Token",token).put("Confirm",true).put("Mode",mode).put("Clear",clearBefore);if(plan!=null)body.put("Plan",plan);if(!target.isEmpty())body.put("Address",target);if(!decisionAt.isEmpty())body.put("DecisionAt",decisionAt);
            commandBusy=true;generation++;updateControls();final int g=generation;final String a=address,f=fingerprint,u=username,p=password,req=body.toString();commands.execute(()->{String error=null;try{JSONObject response=new JSONObject(PinnedClient.action(a,f,u,p,req));if(!response.optBoolean("accepted"))throw new java.io.IOException("Unexpected response");}catch(Exception e){error=e.getMessage();}final String err=error;handler.post(()->{commandBusy=false;if(g==generation){latest=null;receivedAt=0;updateControls();if(visible){if(err!=null&&action.equals("connect")){new AlertDialog.Builder(this).setTitle(tr("Verbindung nicht hergestellt","Connection not established")).setMessage(connectionError(err)+"\n\n"+tr("PC-Status prüfen; kein automatischer Verbindungsversuch.","Check PC status; no automatic retry.")).setPositiveButton("OK",null).show();}else Toast.makeText(this,err==null?tr("Befehl angenommen – Gerätestatus prüfen","Command accepted – verify device status"):tr("Befehl nicht bestätigt – PC prüfen. Nicht automatisch wiederholt.","Command not confirmed – check PC. Not retried automatically.")+" ("+connectionError(err)+")",Toast.LENGTH_LONG).show();poll();}}else updateControls();});});
        }catch(Exception e){commandBusy=false;updateControls();Toast.makeText(this,e.getMessage(),Toast.LENGTH_LONG).show();}
    }
    String connectionError(String reason){
        switch(PinnedClient.commandFailure(reason)){
            case "DECISION_CHANGED": return tr("Entscheidung bereits erledigt oder geändert.","Decision already resolved or changed.");
            case "DECISION_UNAVAILABLE": return tr("Frischer Stillstand und sichere Verbindung erforderlich. PC prüfen.","Fresh idle and safe connection required. Check PC.");
            case "TICKET_EXPIRED": case "CONNECTION_CHANGED": return tr("PC-Status hat sich geändert. Dialog neu öffnen.","PC status changed. Reopen the dialog.");
            case "PC_CODE_REQUIRED": return tr("ESP32 am PC auswählen und den gültigen Code dort eingeben oder speichern.","Select the ESP32 on the PC and enter or save its valid code there.");
            case "TCP_UNREACHABLE": return tr("Der PC erreicht den ESP32 nicht auf TCP-Port 5000. IP und Netzwerk prüfen.","The PC cannot reach the ESP32 on TCP port 5000. Check IP and network.");
            case "ESP_AUTH_FAILED": return tr("ESP32-Authentifizierung fehlgeschlagen. Den Verbindungscode am PC prüfen.","ESP32 authentication failed. Check the pairing code on the PC.");
            case "ESP_NOT_READY": return tr("ESP32 noch nicht bereit oder bereits verbunden. Am PC den ESP-Status prüfen und READY abwarten.","ESP32 not ready or already connected. Check its status on the PC and wait for READY.");
            case "ESP_USB_WAIT": return tr("ESP32 wartet auf den USB-Batterietester. Anschluss vor Ort prüfen.","ESP32 is waiting for the USB battery tester. Check the connection on site.");
            case "USB_NOT_FOUND": case "USB_OPEN_FAILED": return tr("COM-Port am PC nicht verfügbar oder belegt.","COM port unavailable or in use on the PC.");
            case "INVALID_ENDPOINT": return tr("Ungültige Geräteadresse. Private IPv4 und Port 5000 verwenden.","Invalid device address. Use private IPv4 and port 5000.");
            case "DEVICE_UNAVAILABLE": return tr("Geräteverbindung am PC zurzeit gesperrt. Stillstand und Status prüfen.","Device connection currently blocked on the PC. Check idle and status.");
            case "BRIDGE_HANDSHAKE_FAILED": return tr("Die ausgewählte TCP-Bridge antwortet nicht mit dem erwarteten Handshake.","The selected TCP bridge did not return the expected handshake.");
            case "CONNECT_FAILED": case "COMMAND_REJECTED": return tr("PC hat den Befehl abgelehnt. Status im Hauptfenster prüfen.","PC rejected the command. Check the main window status.");
            default: return reason==null?"":reason;
        }
    }
    void clear(String s){latest=null;receivedAt=0;updateControls();status.setText(s);status.setTextColor(amber);deviceState.setText("—");espDiagnostics.setText("—");setWifi(null);for(TextView v:new TextView[]{volt,amp,ah,wh,power,eta})v.setText("—");results.setText("—");chart.set(null,null);}
    String num(double n,int decimals){return String.format(lang.equals("de")?Locale.GERMANY:Locale.US,"%."+decimals+"f",n);}
    void render(JSONObject j){lastKnownActive=j.optBoolean("Running")||j.optBoolean("ResetPending")||j.optBoolean("StopUnconfirmed");latest=j;receivedAt=android.os.SystemClock.elapsedRealtime();updateControls();boolean demo=j.optBoolean("Demo"),connected=j.optBoolean("Connected"),unconfirmed=j.optBoolean("StopUnconfirmed");boolean fresh=!j.isNull("Voltage")&&!j.isNull("Current");status.setText((demo?tr("SIMULATION","SIMULATION"):connected?tr("PC · Tester verbunden","PC · tester connected"):tr("PC · Tester getrennt","PC · tester disconnected"))+"\n"+j.optString("State")+(unconfirmed?" · "+tr("STOPP NICHT BESTÄTIGT","STOP NOT CONFIRMED"):!fresh?" · "+tr("Keine aktuellen Messwerte","No current readings"):""));status.setTextColor(unconfirmed?red:connected&&fresh?green:amber);renderDevice(j);
        volt.setText(fresh?num(j.optDouble("Voltage"),3)+" V":"—");amp.setText(fresh?num(j.optDouble("Current"),2)+" A":"—");power.setText(fresh?num(j.optDouble("Voltage")*j.optDouble("Current"),1)+" W":"—");ah.setText(fresh||demo?num(j.optDouble("Ah"),3)+" Ah":"—");wh.setText(fresh||demo?num(j.optDouble("Wh"),3)+" Wh":"—");JSONObject e=j.optJSONObject("ETA");eta.setText(e!=null&&e.optBoolean("Known")?Math.max(0,(long)Math.ceil(e.optDouble("RemainingSeconds")/60))+" min":"—");chart.set(j.optJSONArray("Points"),j.optJSONObject("Axes"));StringBuilder sb=new StringBuilder();JSONArray a=j.optJSONArray("Results");if(a!=null)for(int i=0;i<a.length();i++){JSONObject q=a.optJSONObject(i);if(q==null)continue;JSONObject phase=q.optJSONObject("Phase");sb.append(phase==null?"":phase.optString("Name")).append(" · ").append(num(q.optDouble("Ah"),3)).append(" Ah · ").append(num(q.optDouble("Wh"),3)).append(" Wh · ").append(q.optString("Status")).append('\n');}String protocol=j.optString("CycleProtocol","");results.setText(!protocol.isEmpty()?protocol:sb.length()==0?"—":sb.toString());}
    final Runnable tick=new Runnable(){public void run(){if(!visible)return;if(receivedAt==0||android.os.SystemClock.elapsedRealtime()-receivedAt>=6000){setWifi(null);syncEarlyDecision();}poll();if(!updateBusy&&(lastUpdateCheck==0||android.os.SystemClock.elapsedRealtime()-lastUpdateCheck>=21600000L))checkUpdates(false);handler.postDelayed(this,2000);}};
    void poll(){if(!visible||busy||commandBusy||password.isEmpty()){updateControls();return;}busy=true;final int g=generation;final String a=address,f=fingerprint,u=username,p=password,l=lang;executor.execute(()->{try{JSONObject j=new JSONObject(PinnedClient.snapshot(a,f,u,p,l));handler.post(()->{busy=false;if(visible&&g==generation&&!commandBusy)render(j);});}catch(Exception e){handler.post(()->{busy=false;if(visible&&g==generation)clear(tr("Keine aktuellen Daten · ","No current data · ")+(e instanceof javax.net.ssl.SSLException?tr("TLS/Fingerabdruck prüfen","Check TLS/fingerprint"):e instanceof java.net.SocketTimeoutException?tr("Zeitüberschreitung: PC-IP, TCP 8766, Firewall und VPN-Routing prüfen.","Timeout: check PC IP, TCP 8766, firewall and VPN routing."):e.getMessage()));});}});}
    @Override protected void onResume(){super.onResume();resumed=true;shownEarlyId="";syncEarlyDecision();poll();}
    @Override protected void onPause(){resumed=false;closeEarlyDialog();super.onPause();}
    @Override protected void onStart(){super.onStart();visible=true;handler.removeCallbacks(tick);handler.post(tick);if(lastUpdateCheck==0||android.os.SystemClock.elapsedRealtime()-lastUpdateCheck>=21600000L)checkUpdates(false);}
    @Override protected void onStop(){visible=false;generation++;handler.removeCallbacks(tick);clear(tr("Anzeige pausiert","Monitoring paused"));super.onStop();}
    @Override protected void onDestroy(){closeEarlyDialog();handler.removeCallbacks(tick);executor.shutdownNow();commands.shutdownNow();updates.shutdownNow();password="";super.onDestroy();}
    final class ChartView extends View {Paint p=new Paint(Paint.ANTI_ALIAS_FLAG);JSONArray points;JSONObject axes;ChartView(){super(MainActivity.this);}void set(JSONArray a,JSONObject b){points=a;axes=b;invalidate();}
        @Override protected void onDraw(Canvas c){super.onDraw(c);float left=dp(47),right=getWidth()-dp(42),top=dp(22),bottom=getHeight()-dp(27);if(right<=left||bottom<=top)return;double min=axes==null?2.5:axes.optDouble("VMin",2.5),max=axes==null?3.65:axes.optDouble("VMax",3.65),am=axes==null?50:axes.optDouble("AMax",50),tm=1;if(points!=null)for(int i=0;i<points.length();i++){JSONObject z=points.optJSONObject(i);if(z==null)continue;min=Math.min(min,z.optDouble("V",min));max=Math.max(max,z.optDouble("V",max));am=Math.max(am,Math.abs(z.optDouble("A",0)));tm=Math.max(tm,z.optDouble("T",0));}if(max<=min)max=min+.1;if(am<=0)am=1;p.setTextSize(dp(10));p.setStyle(Paint.Style.FILL);for(int i=0;i<=5;i++){float y=bottom-(bottom-top)*i/5;p.setColor(0xff3b4a5a);p.setStrokeWidth(1);c.drawLine(left,y,right,y,p);p.setColor(green);c.drawText(num(min+(max-min)*i/5,2),dp(4),y+dp(3),p);p.setColor(red);c.drawText(num(am*i/5,1),right+dp(4),y+dp(3),p);}p.setColor(muted);c.drawText(num(tm/60,1)+" min",right-dp(53),getHeight()-dp(6),p);if(points==null||points.length()==0)return;for(int series=0;series<2;series++){Path path=new Path();boolean first=true;for(int i=0;i<points.length();i++){JSONObject z=points.optJSONObject(i);if(z==null)continue;float x=left+(right-left)*(float)(z.optDouble("T",0)/tm),y=bottom-(bottom-top)*(float)(series==0?(z.optDouble("V",min)-min)/(max-min):Math.abs(z.optDouble("A",0))/am);if(first){path.moveTo(x,y);first=false;}else path.lineTo(x,y);}p.setStyle(Paint.Style.STROKE);p.setStrokeWidth(dp(2));p.setColor(series==0?green:red);c.drawPath(path,p);}p.setStyle(Paint.Style.FILL);}
    }
}
