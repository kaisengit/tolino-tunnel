package local.tolino.tunnel;

import java.util.*;

public class HandshakeTest {
    public static void main(String[] args){
        TimeZone.setDefault(TimeZone.getTimeZone("GMT+01:00"));
        Calendar c=new GregorianCalendar(2026,11,23,15,27,42);
        for(String[] pair:new String[][]{
            {"0s","Tunnel up | Last handshake 15:27:42"},
            {"2m15s","Tunnel up | Last handshake 15:25:27"},
            {"3m0s","Idle or stale | Last handshake 15:24:42"},
            {"1h2m3s","Idle or stale | Last handshake 14:25:39"},
            {"16h0m0s","Idle or stale | Last handshake 2026-12-22 23:27:42"}}){
            String suffix=" | DNS 192.0.2.53";
            String got=Handshake.display("ON | Last handshake "+pair[0]+" ago"+suffix,c.getTimeInMillis());
            if(!got.equals(pair[1]+suffix))throw new AssertionError(got);
        }
        Handshake.FollowUp checks=new Handshake.FollowUp();
        String waiting="ON | No handshake yet | DNS 192.0.2.53";
        if(checks.next(waiting)!=0)throw new AssertionError("unarmed");
        checks.begin();
        for(int delay:new int[]{1500,2500,4000,0,0})
            if(checks.next(waiting)!=delay)throw new AssertionError("retry limit");
        for(String done:new String[]{"ON | Last handshake 0s ago","OFF","ON | DNS restore pending","ON | DNS reset","Unavailable"}){
            checks.begin();
            if(checks.next(waiting)!=1500||checks.next(done)!=0||checks.next(waiting)!=0)
                throw new AssertionError(done);
        }
        checks.begin();
        checks.cancel();
        if(checks.next(waiting)!=0)throw new AssertionError("cancelled");
        System.out.println("Bounded handshake checks and cancellation passed");
        System.out.println("Handshake clock, day boundary, stale label and DNS passed");
    }
}
