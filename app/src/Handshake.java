package local.tolino.tunnel;

import java.text.SimpleDateFormat;
import java.util.*;
import java.util.regex.*;

final class Handshake {
    // Only a successful manual start arms these foreground status reads.
    static final class FollowUp {
        private static final int[] DELAYS={1500,2500,4000};
        private int index=DELAYS.length;
        void begin(){index=0;}
        void cancel(){index=DELAYS.length;}
        int next(String status){
            if(!status.startsWith("ON | No handshake yet"))cancel();
            return index<DELAYS.length?DELAYS[index++]:0;
        }
    }

    // Protocol 2 rounds elapsed time to seconds. Use the same device clock.
    private static final Pattern AGE=Pattern.compile("Last handshake (?:(\\d+)h)?(?:(\\d+)m)?(\\d+)s ago");
    private static long number(String s){return s==null?0:Long.parseLong(s);}
    static String display(String status,long now){
        Matcher m=AGE.matcher(status);
        if(!m.find())return status.replace("ON |","Tunnel up |");
        long seconds=number(m.group(1))*3600+number(m.group(2))*60+number(m.group(3));
        Date at=new Date(((now+500)/1000-seconds)*1000);
        SimpleDateFormat day=new SimpleDateFormat("yyyy-MM-dd",Locale.US);
        boolean today=day.format(at).equals(day.format(new Date(now)));
        String stamp=new SimpleDateFormat(today?"HH:mm:ss":"yyyy-MM-dd HH:mm:ss",Locale.US).format(at);
        String label=seconds>=180?"Idle or stale |":"Tunnel up |";
        return status.substring(0,m.start()).replace("ON |",label)+"Last handshake "+stamp+status.substring(m.end());
    }
}
