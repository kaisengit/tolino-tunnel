package local.tolino.tunnel;

import java.net.*;
import java.util.Locale;

// Only these display fields are retained. Never render raw profile lines.
final class Profile {
    String host="", port="", dns="", addresses="", routes="", mtu="", keepalive="";
    static String append(String old,String value){
        return old.length()==0?value:old+", "+value;
    }
    Profile(String raw){
        boolean peer=false;
        for(String line:raw.split("\n")){
            int comment=line.indexOf('#');
            String s=(comment<0?line:line.substring(0,comment)).trim();
            if(s.equalsIgnoreCase("[Peer]")){peer=true;continue;}
            int eq=s.indexOf('=');
            if(eq<1)continue;
            String k=s.substring(0,eq).trim().toLowerCase(Locale.US);
            String v=s.substring(eq+1).trim();
            if(!peer){
                if(k.equals("mtu"))mtu=v;
                if(k.equals("dns"))dns=append(dns,v);
                if(k.equals("address"))addresses=append(addresses,v);
            }else if(k.equals("endpoint")){
                int colon=v.lastIndexOf(':');
                if(colon<=0)continue;
                host=v.substring(0,colon).trim();
                if(host.startsWith("[")&&host.endsWith("]"))host=host.substring(1,host.length()-1);
                port=v.substring(colon+1).trim();
            }else if(k.equals("allowedips"))routes=append(routes,v);
            else if(k.equals("persistentkeepalive"))keepalive=v;
        }
    }
    String summary(){
        return "Endpoint    "+host+"\nPort    "+port+
            "\nVPN DNS    "+(dns.length()==0?"Use Wi-Fi DNS":dns)+
            "\nAddress    "+addresses+"\nAllowed IPs    "+routes+
            "\nKeepalive    "+(keepalive.length()==0||keepalive.equals("0")?"Off":keepalive+" s")+"    MTU    "+(mtu.isEmpty()?"1280":mtu);
    }
    String resolve() throws UnknownHostException {
        if(host.length()==0||host.indexOf('/')>=0||host.indexOf(' ')>=0)
            throw new IllegalArgumentException();
        int n=Integer.parseInt(port);
        if(n<1||n>65535)throw new IllegalArgumentException();
        InetAddress[] result=InetAddress.getAllByName(host);
        for(InetAddress ip:result)if(ip instanceof Inet4Address)return ip.getHostAddress();
        if(result.length==0)throw new UnknownHostException();
        return result[0].getHostAddress();
    }
}
