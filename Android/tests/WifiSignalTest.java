package de.madplayer.batterylab;
public final class WifiSignalTest {
 public static void main(String[] args) {
    int[][] cases={{-55,4},{-56,3},{-67,3},{-68,2},{-75,2},{-76,1},{-127,1},{-128,0},{0,0}};
    for(int[] c:cases) if(WifiSignal.bars("WLAN",true,true,c[0])!=c[1]) throw new AssertionError("RSSI "+c[0]);
    if(WifiSignal.bars("LAN",true,true,-50)!=0 || WifiSignal.bars("WLAN",false,true,-50)!=0 || WifiSignal.bars("WLAN",true,false,-50)!=0) throw new AssertionError("Invalid RSSI state");
    System.out.println("WifiSignal tests passed");
 }
}
