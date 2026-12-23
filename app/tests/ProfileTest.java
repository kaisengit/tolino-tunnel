package local.tolino.tunnel;
public class ProfileTest {
    public static void main(String[] args)throws Exception{
        String raw="[Interface]\r\nPrivateKey = SECRET1\r\nAddress = 10.1.2.3/32\r\nDNS = 192.0.2.53\r\n[Peer]\r\nPublicKey = SECRET2\r\nPresharedKey = SECRET3\r\nEndpoint = example.org:51820 # SECRET4\r\nAllowedIPs = 0.0.0.0/0, ::/0\r\nPersistentKeepalive = 25\r\n";
        Profile p=new Profile(raw);
        String s=p.summary();
        for(String want:new String[]{"example.org","51820","192.0.2.53","10.1.2.3/32","0.0.0.0/0, ::/0","25 s"})
            if(!s.contains(want))throw new AssertionError(want);
        if(s.contains("SECRET"))throw new AssertionError("Unexpected key or comment");
        Profile v6=new Profile(raw.replace("example.org","[2001:db8::1]"));
        if(!v6.host.equals("2001:db8::1")||v6.resolve().indexOf(':')<0)throw new AssertionError();
        if(!"192.0.2.1".equals(new Profile(raw.replace("example.org","192.0.2.1")).resolve()))throw new AssertionError();
        try{new Profile(raw.replace("51820","invalid")).resolve();throw new AssertionError();}
        catch(IllegalArgumentException expected){}
        String sample="\ufeff"+raw.replace("DNS =", "DNS = 192.0.2.52 # first\r\nDNS =")
            .replace("AllowedIPs =","AllowedIPs = 192.0.2.0/24 # routes\r\nAllowedIPs =");
        java.util.Map<String,String> form=ProfileEditor.values(sample);
        if(form.toString().contains("SECRET")||!ProfileEditor.apply(sample,form).equals(sample))throw new AssertionError();
        form.put("PersistentKeepalive","60");
        if(!ProfileEditor.apply(sample,form).equals(sample.replace(" = 25"," = 60")))throw new AssertionError();
        form.put("DNS","");form.put("MTU","1400");form.put("ListenPort","33333");
        form.put("AllowedIPs","::/0");form.put("Endpoint","[2001:db8::1]:51820");
        form.put("Address","2001:db8::2/128");
        String changed=ProfileEditor.apply(sample,form);
        if(!ProfileEditor.values(changed).equals(form)||changed.contains("DNS =")||
           !changed.contains("MTU = 1400\r\nListenPort = 33333\r\n[Peer]")||
           !changed.contains("# routes")||!changed.contains("# first"))throw new AssertionError();
        for(String secret:new String[]{"SECRET1","SECRET2","SECRET3","SECRET4"})
            if(!changed.contains(secret))throw new AssertionError();
        String shortForm=raw.substring(0,raw.indexOf("\r\nPersistent")).replace("\r","");
        form=ProfileEditor.values(shortForm);
        form.put("PersistentKeepalive","0");
        if(!ProfileEditor.apply(shortForm,form).equals(shortForm+"\nPersistentKeepalive = 0\n"))throw new AssertionError();
        for(String[] pair:new String[][]{{"PersistentKeepalive","65536"},{"Endpoint","host:0"},
            {"DNS","192.0.2.53\nPrivateKey = x"},{"Address",""},{"MTU","575"},{"AllowedIPs","#"}}){
            try{ProfileEditor.validate(pair[0],pair[1]);throw new AssertionError(pair[0]);}
            catch(IllegalArgumentException expected){}
        }
        System.out.println("Editor round trips, field changes, key preservation and invalid input passed");
        System.out.println("Profile display, secret exclusion, endpoint parsing passed");
    }
}
