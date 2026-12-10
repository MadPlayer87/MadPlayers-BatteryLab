package de.madplayer.batterylab;
public class PinnedClientTest { public static void main(String[] args) throws Exception {
 if(!PinnedClient.host("https://192.168.1.5:8766").equals("192.168.1.5"))throw new AssertionError();
 for(String s:new String[]{"https://example.com","8.8.8.8","192.168.1.256","192.168.1.1:5000","192.168.1.1/path","172.32.0.1"}){try{PinnedClient.host(s);throw new AssertionError(s);}catch(IllegalArgumentException expected){}}
 String p="ab".repeat(32);if(!PinnedClient.pin("SHA-256: "+p).equals(p))throw new AssertionError();
 try{PinnedClient.pin("abcd");throw new AssertionError();}catch(IllegalArgumentException expected){}
 System.out.println("Endpoint and fingerprint validation: PASS");
 }}
