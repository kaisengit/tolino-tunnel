package local.tolino.tunnel;

import android.app.IntentService;
import android.content.*;
import android.net.*;
import android.os.SystemClock;
import java.io.*;

// Wi-Fi events only. No wake lock, periodic network checks or boot receiver.
public class WifiRecovery extends IntentService {
    static final Object LOCK=new Object();
    static final String UPDATED="local.tolino.tunnel.UPDATED";
    public WifiRecovery(){super("TolinoWifi");}
    public static class Receiver extends BroadcastReceiver {
        public void onReceive(Context c,Intent i){
            if(c.getSharedPreferences("tunnel",0).contains("session"))
                c.startService(new Intent(c,WifiRecovery.class));
        }
    }
    static String ask(String cmd)throws IOException{
        LocalSocket s=new LocalSocket();
        try{
            s.connect(new LocalSocketAddress("tolinowg",LocalSocketAddress.Namespace.RESERVED));
            if(s.getPeerCredentials().getUid()!=0)throw new IOException();
            s.setSoTimeout(30000);
            byte[] data=cmd.getBytes("UTF-8");OutputStream out=s.getOutputStream();
            out.write((data.length+"\n").getBytes("US-ASCII"));out.write(data);out.flush();
            String response=new BufferedReader(new InputStreamReader(s.getInputStream(),"UTF-8")).readLine();
            if(response==null)throw new IOException();return response;
        }finally{s.close();}
    }

    static String boot(){
        try{
            BufferedReader r=new BufferedReader(new FileReader("/proc/sys/kernel/random/boot_id"));
            try{return r.readLine();}finally{r.close();}
        }catch(IOException e){return "";}
    }
    static boolean wanted(SharedPreferences p){
        String id=p.getString("session","");
        return !id.isEmpty()&&id.equals(boot());
    }
    static boolean online(Context c){
        ConnectivityManager m=(ConnectivityManager)c.getSystemService(CONNECTIVITY_SERVICE);
        NetworkInfo n=m.getNetworkInfo(ConnectivityManager.TYPE_WIFI);
        return n!=null&&n.isConnected();
    }
    static boolean routeLost(){
        boolean split=false,host=false;
        try{
            BufferedReader r=new BufferedReader(new FileReader("/proc/net/route"));
            try{
                String s;
                while((s=r.readLine())!=null){
                    String[] f=s.split("\\s+");
                    if(f.length<8)continue;
                    if(f[0].equals("wgtolino")&&f[7].equals("00000080"))split=true;
                    if(f[0].equals("wlan0")&&f[6].equals("42761")&&f[7].equals("FFFFFFFF"))host=true;
                }
            }finally{r.close();}
        }catch(IOException ignored){}
        return split&&!host;
    }
    static void disarm(SharedPreferences p){
        p.edit().remove("session").remove("resumeIssue").commit();
    }
    static String display(String status,boolean wanted,boolean online,boolean broken){
        if(status.startsWith("ON | Route cleanup"))return "VPN off | Route cleanup pending. Retry Disconnect. If it persists, restart the reader.";
        if(status.startsWith("ON | DNS restore"))return "VPN off | DNS restore pending. Retry Disconnect. If it persists, restart the reader.";
        if(status.startsWith("ON | DNS reset"))return "VPN DNS lost | Disconnect and reconnect.";
        if(!status.startsWith("ON"))return wanted?(online?"Reconnect pending":"Paused until Wi-Fi returns"):status;
        if(!online)return "Paused | Wi-Fi unavailable";
        if(broken)return "Stalled | Missing Wi-Fi route";
        if(status.contains("No handshake"))return status.replace("ON |","Waiting |");
        return Handshake.display(status,System.currentTimeMillis());
    }
    protected void onHandleIntent(Intent intent){
        SharedPreferences p=getSharedPreferences("tunnel",0);
        synchronized(LOCK){
            if(!wanted(p)){disarm(p);return;}
            try{
                String current=ask("status");
                if(current.startsWith("ON")){
                    if(!current.startsWith("ON | DNS ")&&!current.startsWith("ON | Route cleanup")&&online(this)&&!routeLost())return;
                    if(!ask("stop").equals("OFF"))return;
                }
            }catch(IOException e){return;}
        }
        // Give DHCP and Android's default DNS interface time to settle.
        for(int delay:new int[]{800,1800,3500}){
            if(!online(this))break;
            SystemClock.sleep(delay);
            synchronized(LOCK){
                if(!wanted(p)||!online(this))break;
                try{
                    if(!ask("status").equals("OFF"))break;
                    String raw=p.getString("data","");
                    String ip=new Profile(raw).resolve();
                    if(!online(this))break;
                    String result=ask("start\n"+ip+"\n"+raw);
                    if(result.startsWith("ON")){
                        p.edit().remove("resumeIssue").apply();break;
                    }
                    p.edit().putString("resumeIssue",result).apply();
                }catch(IOException e){p.edit().putString("resumeIssue","Check Wi-Fi and endpoint DNS.").apply();}
                catch(IllegalArgumentException e){break;}
            }
        }
        sendBroadcast(new Intent(UPDATED).setPackage(getPackageName()));
    }
}
