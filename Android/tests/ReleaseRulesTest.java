package de.madplayer.batterylab;
public final class ReleaseRulesTest {
 public static void main(String[] args)throws Exception {
  if(!ReleaseRules.newer("2.7.18","2.7.17")||!ReleaseRules.newer("2.10.0","2.9.9")||ReleaseRules.newer("2.7.17","2.7.17")||ReleaseRules.newer("2.7.16","2.7.17")||ReleaseRules.newer("2.7.18-beta","2.7.17"))throw new AssertionError("version");
  if(!ReleaseRules.allowed(ReleaseRules.API)||!ReleaseRules.allowed("https://release-assets.githubusercontent.com/a?x=1")||ReleaseRules.allowed("https://github.com.evil.example/a")||ReleaseRules.allowed("http://github.com/a")||ReleaseRules.allowed("https://user@github.com/a")||ReleaseRules.allowed("https://github.com:444/a"))throw new AssertionError("URL");
  String hash="a".repeat(64),name="BatteryLab-Companion-2.7.18-release.apk";
  if(!ReleaseRules.checksum(hash+"  "+name+"\n",name).equals(hash))throw new AssertionError("checksum");
  for(String raw:new String[]{hash+"  other.apk",hash+"  "+name+"\n"+hash+"  "+name,"broken  "+name}){try{ReleaseRules.checksum(raw,name);throw new AssertionError("accepted invalid checksum");}catch(java.io.IOException expected){}}
  System.out.println("ReleaseRules tests passed");
 }
}
