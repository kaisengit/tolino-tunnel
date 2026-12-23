package local.tolino.tunnel;

import android.app.*;
import android.content.*;
import android.graphics.*;
import android.net.*;
import android.os.*;
import android.view.*;
import android.widget.*;
import java.io.*;
import java.net.*;
import java.util.*;

public class Main extends Activity {
    LinearLayout layout, choices;
    ScrollView scroll;
    boolean confirming;
    TextView title, state, profile, note, details, network;
    Button edit, toggle, pick, erase, test, refresh, check, wifi;
    SharedPreferences prefs;
    boolean active, busy, pendingRefresh;
    int dp(int n){return Math.round(n*getResources().getDisplayMetrics().density);}
    TextView label(String t,int size,boolean bold){
        TextView v=new TextView(this);
        v.setText(t);v.setTextColor(Color.BLACK);v.setTextSize(size);
        if(bold)v.setTypeface(Typeface.DEFAULT_BOLD);
        v.setPadding(0,dp(6),0,dp(6));layout.addView(v);return v;
    }
    Button button(String t, final String action){
        Button b=new Button(this);b.setText(t);b.setTextSize(18);b.setMinHeight(dp(54));
        b.setOnClickListener(new View.OnClickListener(){public void onClick(View v){click(action);}});
        layout.addView(b);return b;
    }
    public void onCreate(Bundle b){
        super.onCreate(b);
        prefs=getSharedPreferences("tunnel",MODE_PRIVATE);
        scroll=new ScrollView(this);scroll.setBackgroundColor(Color.WHITE);
        layout=new LinearLayout(this);layout.setOrientation(LinearLayout.VERTICAL);
        layout.setPadding(dp(22),dp(22),dp(22),dp(36));scroll.addView(layout);setContentView(scroll);
        title=label("Tolino Tunnel",29,true);
        label("WIREGUARD   /   EPOS 2",13,true);
        state=label("Checking service...",22,true);
        network=label("",17,true);
        profile=label("",18,true);
        details=label("",16,false);
        choices=new LinearLayout(this);choices.setOrientation(LinearLayout.VERTICAL);layout.addView(choices);
        toggle=button("Connect","toggle");
        note=label("",16,false);
        edit=button("Edit profile","edit");
        check=button("Check endpoint","lookup");
        wifi=button("Wi-Fi settings","wifi");
        refresh=button("Refresh status","status");
        pick=button("Import .conf","pick");
        test=button("Run offline test","test");
        erase=button("Forget profile","forget");
        label("Resumes on Wi-Fi return until Disconnect or reboot. Uses profile DNS when specified. No kill switch. Local and more specific routes may bypass the tunnel. After restarting the reader, tap Connect to start the tunnel.",15,false);
        update(false);
    }
    boolean visible;
    final Handler handler=new Handler();
    final Handshake.FollowUp followUp=new Handshake.FollowUp();
    final Runnable checkHandshake=new Runnable(){
        public void run(){
            if(visible&&!busy&&!confirming&&!editing&&!isFinishing())Main.this.run("status",null,true);
        }
    };
    protected void onPause(){
        visible=false;
        handler.removeCallbacks(checkHandshake);
        followUp.cancel();
        super.onPause();
    }
    protected void onResume(){super.onResume();visible=true;if(editing)return;closeChoices();if(!busy)run("status",null);}
    String wifiProblem(){
        android.net.wifi.WifiManager w=(android.net.wifi.WifiManager)getApplicationContext().getSystemService(WIFI_SERVICE);
        if(w==null||!w.isWifiEnabled())return "Wi-Fi is off. Open Wi-Fi settings.";
        ConnectivityManager cm=(ConnectivityManager)getSystemService(CONNECTIVITY_SERVICE);
        NetworkInfo info=cm.getNetworkInfo(ConnectivityManager.TYPE_WIFI);
        return info!=null&&info.isConnected()?"":"Wi-Fi is on but disconnected. Join a network.";
    }
    final BroadcastReceiver changes=new BroadcastReceiver(){
        public void onReceive(Context c,Intent i){
            showNetwork();
            if(!confirming&&!editing){if(!busy)run("status",null);else pendingRefresh=true;}
        }
    };
    void showNetwork(){
        String problem=wifiProblem();
        network.setText(problem.length()==0?"Wi-Fi connected":problem);
    }
    protected void onStart(){
        super.onStart();
        IntentFilter filter=new IntentFilter(ConnectivityManager.CONNECTIVITY_ACTION);
        filter.addAction(android.net.wifi.WifiManager.WIFI_STATE_CHANGED_ACTION);
        filter.addAction(WifiRecovery.UPDATED);
        registerReceiver(changes,filter);
    }
    protected void onStop(){unregisterReceiver(changes);super.onStop();}
    void update(boolean ready){
        showNetwork();
        boolean has=prefs.contains("data");
        details.setVisibility(has?View.VISIBLE:View.GONE);
        details.setText(has?new Profile(prefs.getString("data","")).summary():"");
        edit.setEnabled(!busy&&ready&&has&&!active);
        edit.setText(active?"Disconnect to edit profile":"Edit profile");
        check.setEnabled(!busy&&ready&&has&&!active);
        wifi.setEnabled(!busy);
        profile.setText(has?prefs.getString("name","Profile"):"No profile. Copy a .conf file to the reader or its Download folder, then eject USB storage.");
        toggle.setText(active?"Disconnect":"Connect");toggle.setEnabled(!busy&&ready&&(active||has));
        pick.setEnabled(!busy&&ready&&!active);test.setEnabled(!busy&&ready&&!active);
        erase.setEnabled(!busy&&has&&!active);refresh.setEnabled(!busy);
    }
    void closeChoices(){
        confirming=false;
        choices.removeAllViews();
        for(View v:new View[]{edit,toggle,pick,note,refresh,test,erase,check,wifi})v.setVisibility(View.VISIBLE);
        layout.invalidate();
    }
    void showChoices(String message){
        confirming=true;
        for(View v:new View[]{edit,toggle,pick,note,refresh,test,erase,check,wifi})v.setVisibility(View.GONE);
        TextView m=new TextView(this);m.setTextColor(Color.BLACK);m.setTextSize(18);
        m.setText(message);m.setPadding(0,dp(16),0,dp(16));choices.addView(m);
        choice("Cancel",new Runnable(){public void run(){}});
        scroll.scrollTo(0,0);
    }
    void choice(String text,final Runnable action){
        Button b=new Button(this);b.setText(text);b.setTextSize(18);b.setMinHeight(dp(60));
        b.setOnClickListener(new View.OnClickListener(){public void onClick(View v){
            closeChoices();action.run();
        }});choices.addView(b);
    }
    public void onBackPressed(){if(editing){if(!busy)finishEdit(false);}else if(confirming)closeChoices();else super.onBackPressed();}
    void click(String what){
        if(busy)return;
        if(what.equals("edit")){openEditor();return;}
        if(what.equals("cancelEdit")){finishEdit(false);return;}
        if(what.equals("saveEdit")){saveEdit();return;}
        if(what.equals("wifi")){
            startActivity(new Intent(android.provider.Settings.ACTION_WIFI_SETTINGS));return;
        }
        if(what.equals("pick")){choose();return;}
        if(what.equals("forget")){
            showChoices("Remove the saved profile from this app? The original file is unchanged.");
            choice("Forget",new Runnable(){public void run(){
                if(prefs.edit().clear().commit()){update(true);note.setText("Profile removed.");}
                else note.setText("Could not remove the profile.");
            }});return;
        }
        if(what.equals("toggle")){
            if(active){run("stop",null);return;}
            showChoices("Connect all apps using the profile routes and DNS? Wi-Fi loss pauses the tunnel. It reconnects when Wi-Fi returns. Traffic can bypass it during this gap.");
            choice("Connect now",new Runnable(){public void run(){Main.this.run("start",null);}});return;
        }
        run(what,null);
    }
    boolean editing;
    LinearLayout home;
    String original;
    TextView feedback;
    Button saveButton,cancelButton;
    final Map<String,EditText> inputs=new LinkedHashMap<String,EditText>();
    void openEditor(){
        if(active||!prefs.contains("data"))return;
        editing=true;
        original=prefs.getString("data","");
        Map<String,String> values=ProfileEditor.values(original);
        home=layout;
        layout=new LinearLayout(this);
        layout.setOrientation(LinearLayout.VERTICAL);
        layout.setPadding(dp(18),dp(12),dp(18),dp(36));
        layout.setFocusableInTouchMode(true);
        label("Edit profile",25,true);
        label("Only the saved copy changes. Keys stay hidden and unchanged.",16,false);
        saveButton=button("Save profile","saveEdit");
        cancelButton=button("Cancel","cancelEdit");
        feedback=label("",16,true);
        feedback.setVisibility(View.GONE);
        String[] captions={"Keepalive in seconds","DNS servers","MTU","Endpoint","Tunnel addresses","Allowed IPs","Local listen port"};
        String[] hints={"0 or blank turns it off. Smaller numbers send more often.",
            "Up to 3 IPs, separated by commas. Blank uses Wi-Fi DNS.",
            "576 to 1500. Blank uses 1280.","Host:port or [IPv6]:port",
            "Separate addresses with commas.","Separate networks with commas.","Blank or 0 selects a port automatically."};
        for(int i=0;i<ProfileEditor.fields.length;i++){
            String k=ProfileEditor.fields[i];
            label(captions[i],18,true);
            label(hints[i],15,false);
            EditText input=new EditText(this);
            input.setSaveEnabled(false);
            input.setTextColor(Color.BLACK);input.setTextSize(19);
            input.setSingleLine(true);
            input.setInputType(k.equals("MTU")||k.equals("PersistentKeepalive")||k.equals("ListenPort")
                ?android.text.InputType.TYPE_CLASS_NUMBER
                :android.text.InputType.TYPE_CLASS_TEXT|android.text.InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS);
            input.setText(values.get(k));
            inputs.put(k,input);layout.addView(input);
        }
        scroll.removeView(home);scroll.addView(layout);layout.requestFocus();scroll.scrollTo(0,0);
    }
    void hideKeyboard(){
        ((android.view.inputmethod.InputMethodManager)getSystemService(INPUT_METHOD_SERVICE))
            .hideSoftInputFromWindow(scroll.getWindowToken(),0);
    }
    void finishEdit(boolean saved){
        hideKeyboard();
        editing=false;original=null;inputs.clear();
        scroll.removeView(layout);layout=home;scroll.addView(layout);
        feedback=null;saveButton=cancelButton=null;
        scroll.scrollTo(0,0);
        run(saved?"saved":"status",null);
    }
    void editMessage(String message){
        hideKeyboard();
        feedback.setText(message);feedback.setVisibility(View.VISIBLE);
        layout.requestFocus();scroll.scrollTo(0,0);
    }
    void saveEdit(){
        final Map<String,String> form=new LinkedHashMap<String,String>();
        for(String k:inputs.keySet())form.put(k,inputs.get(k).getText().toString());
        final String before=original;
        busy=true;saveButton.setEnabled(false);cancelButton.setEnabled(false);
        for(EditText input:inputs.values())input.setEnabled(false);
        editMessage("Checking profile...");
        new AsyncTask<Void,Void,String>(){
            protected String doInBackground(Void...unused){
                synchronized(WifiRecovery.LOCK){
                    try{
                        if(!before.equals(prefs.getString("data",null)))return "Profile changed. Cancel and reopen the editor.";
                        if(WifiRecovery.wanted(prefs)||!"OFF".equals(ask("status")))return "Disconnect before editing.";
                        String raw=ProfileEditor.apply(before,form);
                        if(raw.getBytes("UTF-8").length>32000)return "Profile exceeds 32 KB.";
                        String result=ask("check\n\n"+raw);
                        if(!result.equals("OK")&&!result.startsWith("OK DNS "))return result;
                        if(!prefs.edit().putString("data",raw).commit()){
                            prefs.edit().putString("data",before).commit();
                            return "Could not save profile. Check free space.";
                        }
                        return null;
                    }catch(IllegalArgumentException e){return e.getMessage();}
                    catch(IOException e){return "Cannot reach service. Try again.";}
                }
            }
            protected void onPostExecute(String error){
                if(isFinishing()||isDestroyed())return;
                busy=false;
                if(error==null){finishEdit(true);return;}
                saveButton.setEnabled(true);cancelButton.setEnabled(true);
                for(EditText input:inputs.values())input.setEnabled(true);
                editMessage(error);
            }
        }.execute();
    }
    void choose(){
        final TreeMap<String,File> files=new TreeMap<String,File>();
        for(String root:new String[]{Environment.getExternalStorageDirectory().getPath(),"/sdcard","/storage/sdcard1"}){
            for(String dir:new String[]{"","Download","Downloads","wireguard"}){
                File[] list=new File(root,dir).listFiles();if(list==null)continue;
                for(File f:list)if(f.isFile()&&f.getName().toLowerCase(Locale.US).endsWith(".conf"))files.put(f.getPath(),f);
            }
            if(!files.isEmpty())break;
        }
        if(files.isEmpty()){note.setText("No .conf files found. Eject USB storage and retry.");return;}
        showChoices("Choose one profile");
        for(final File f:files.values())choice(f.getPath(),new Runnable(){
            public void run(){Main.this.run("check",f);}
        });
    }
    String read(File f)throws IOException{
        FileInputStream in=new FileInputStream(f);
        try{
            ByteArrayOutputStream out=new ByteArrayOutputStream();byte[] b=new byte[2048];int n;
            while((n=in.read(b))!=-1){if(out.size()+n>32000)throw new IOException();out.write(b,0,n);}
            return out.toString("UTF-8");
        }finally{in.close();}
    }
    String ask(String cmd)throws IOException{return WifiRecovery.ask(cmd);}
    void run(final String action,final File file){
        run(action,file,false);
    }
    int requestId;
    void run(final String action,final File file,boolean quiet){
        final int request=++requestId;
        handler.removeCallbacks(checkHandshake);
        if(!action.equals("status"))followUp.cancel();
        if(!quiet){busy=true;update(false);note.setText("Working...");}
        new AsyncTask<Void,Void,String[]>(){
            protected String[] doInBackground(Void...unused){
                synchronized(WifiRecovery.LOCK){
                String msg="";
                try{
                    if(action.equals("saved"))msg="Profile saved. Tap Connect to use it.";
                    if(action.equals("stop"))WifiRecovery.disarm(prefs);
                    if(!ask("version").equals("2"))return new String[]{"Unavailable","Boot the updated DNS service first."};
                    if(file!=null){
                        String raw;
                        try{raw=read(file);}catch(IOException e){return new String[]{ask("status"),"Cannot read file (32 KB maximum)."};}
                        msg=ask("check\n\n"+raw);
                        if(msg.startsWith("OK")){
                            boolean saved=prefs.edit().putString("data",raw).putString("name",file.getName()).commit();
                            msg=saved?("Saved privately. "+(msg.startsWith("OK DNS")?msg.substring(3)+". ":"")+"Remove the original from shared storage."):"Could not save profile.";
                        }
                    }else if(action.equals("start")||action.equals("lookup")){
                        String issue=wifiProblem();
                        if(issue.length()!=0)return new String[]{ask("status"),issue};
                        String raw=prefs.getString("data","");
                        String addr;
                        try{addr=new Profile(raw).resolve();}
                        catch(IllegalArgumentException e){return new String[]{ask("status"),"Invalid endpoint. Check the hostname and port."};}
                        catch(UnknownHostException e){
                            issue=wifiProblem();
                            return new String[]{ask("status"),issue.length()!=0?issue:"Wi-Fi DNS could not resolve the endpoint. The VPN DNS server is used only after connecting."};
                        }
                        if(action.equals("lookup"))return new String[]{ask("status"),"Endpoint address found: "+addr+"\nNo VPN connection attempted."};
                        msg=ask("start\n"+addr+"\n"+raw);
                        if(msg.startsWith("ON"))prefs.edit().putString("session",WifiRecovery.boot()).remove("resumeIssue").commit();
                    }else if(!action.equals("status")&&!action.equals("saved"))msg=ask(action);
                    String live=ask("status");
                    boolean wanted=WifiRecovery.wanted(prefs);
                    boolean online=WifiRecovery.online(Main.this);
                    boolean lost=live.startsWith("ON")&&WifiRecovery.routeLost();
                    if(wanted&&action.equals("status")&&msg.length()==0)msg=prefs.getString("resumeIssue","");
                    return new String[]{live,msg,WifiRecovery.display(live,wanted,online,lost),wanted?"1":"0"};
                }catch(IOException e){return new String[]{"Unavailable","Service unavailable. Wait for startup and refresh."};}
            }
            }
            protected void onPostExecute(String[] r){
                if(isFinishing()||request!=requestId)return;
                state.setText(r.length>2?r[2]:r[0]);active=r[0].startsWith("ON")||(r.length>3&&r[3].equals("1"));
                note.setText(r[1].startsWith("ON")||r[1].equals("OFF")?"":r[1]);
                busy=false;update(!r[0].equals("Unavailable"));
                if(visible){
                    if(action.equals("start")&&r[1].startsWith("ON |"))followUp.begin();
                    int delay=followUp.next(r[0]);
                    if(delay>0)handler.postDelayed(checkHandshake,delay);
                }
                if(pendingRefresh){pendingRefresh=false;if(action.equals("status"))Main.this.run("status",null);}
            }
        }.execute();
    }
}
