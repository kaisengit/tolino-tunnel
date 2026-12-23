package local.tolino.tunnel;

import java.util.*;

// The form only receives these values. Keys and comments stay in the original text.
final class ProfileEditor {
    static final String[] fields={"PersistentKeepalive","DNS","MTU","Endpoint","Address","AllowedIPs","ListenPort"};
    static boolean peer(String k){
        return k.equals("PersistentKeepalive")||k.equals("Endpoint")||k.equals("AllowedIPs");
    }
    static String key(String line){
        int eq=line.indexOf('=');
        if(eq>0)for(String k:fields)if(k.equalsIgnoreCase(line.substring(0,eq).trim()))return k;
        return null;
    }
    static String code(String line){
        int hash=line.indexOf('#');
        return (hash<0?line:line.substring(0,hash)).trim();
    }
    static Map<String,String> values(String raw){
        Map<String,String> result=new LinkedHashMap<String,String>();
        for(String k:fields)result.put(k,"");
        for(String line:raw.split("\n")){
            String s=code(line), k=key(s);
            if(k!=null)result.put(k,Profile.append(result.get(k),s.substring(s.indexOf('=')+1).trim()));
        }
        return result;
    }
    static void number(String name,String s,int min,int max){
        if(!s.matches("[0-9]{1,5}")||Integer.parseInt(s)<min||Integer.parseInt(s)>max)
            throw new IllegalArgumentException(name+" must be "+min+" to "+max+".");
    }
    static void validate(String k,String s){
        if(s.matches("(?s).*[\\p{Cntrl}#=].*"))throw new IllegalArgumentException("Invalid character in "+k+".");
        if(k.equals("Endpoint")){
            int colon=s.lastIndexOf(':');
            if(colon<1||!s.substring(0,colon).matches("[a-zA-Z0-9._-]+|\\[[a-fA-F0-9:.]+\\]"))
                throw new IllegalArgumentException("Use host:port or [IPv6]:port.");
            number("Endpoint port",s.substring(colon+1),1,65535);
        }else if(k.equals("Address")||k.equals("AllowedIPs")){
            if(s.isEmpty())throw new IllegalArgumentException(k+" is required.");
        }else if(!s.isEmpty()&&!k.equals("DNS")){
            if(k.equals("MTU"))number(k,s,576,1500);
            else number(k,s,0,65535);
        }
    }
    static void appendMissing(StringBuilder out,Map<String,String> changes,boolean peer,String newline){
        for(String k:fields)if(peer(k)==peer&&changes.containsKey(k)){
            String v=changes.remove(k);
            if(!v.isEmpty()){
                if(out.length()>0&&out.charAt(out.length()-1)!='\n')out.append(newline);
                out.append(k).append(" = ").append(v).append(newline);
            }
        }
    }
    static String apply(String raw,Map<String,String> form){
        Map<String,String> old=values(raw), changes=new LinkedHashMap<String,String>();
        for(String k:fields){
            String v=form.get(k).trim();
            if(!v.equals(old.get(k))){
                validate(k,v);
                changes.put(k,v);
            }
        }
        if(changes.isEmpty())return raw;
        String newline=raw.contains("\r\n")?"\r\n":"\n";
        StringBuilder out=new StringBuilder();
        Set<String> replaced=new HashSet<String>();
        for(String line:raw.split("(?<=\n)")){
            String s=code(line),k=key(s);
            if(s.equals("[Peer]")){
                for(String done:replaced)changes.remove(done);
                appendMissing(out,changes,false,newline);
            }
            if(k==null||!changes.containsKey(k)){out.append(line);continue;}
            String v=changes.get(k);
            if(replaced.add(k)&&!v.isEmpty())out.append(k).append(" = ").append(v);
            int hash=line.indexOf('#');
            if(hash>=0)out.append(" ").append(line.substring(hash));
            else if(line.endsWith("\n"))out.append(line.endsWith("\r\n")?"\r\n":"\n");
        }
        for(String k:replaced)changes.remove(k);
        appendMissing(out,changes,true,newline);
        return out.toString();
    }
}
