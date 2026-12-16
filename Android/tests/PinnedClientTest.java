package de.madplayer.batterylab;
public class PinnedClientTest { public static void main(String[] args) throws Exception {
 if(!PinnedClient.host("https://192.168.1.5:8766").equals("192.168.1.5"))throw new AssertionError();
 for(String s:new String[]{"https://example.com","8.8.8.8","192.168.1.256","192.168.1.1:5000","192.168.1.1/path","172.32.0.1"}){try{PinnedClient.host(s);throw new AssertionError(s);}catch(IllegalArgumentException expected){}}
 String p="ab".repeat(32);if(!PinnedClient.pin("SHA-256: "+p).equals(p))throw new AssertionError();
 try{PinnedClient.pin("abcd");throw new AssertionError();}catch(IllegalArgumentException expected){}
 PinnedClient.validateLogin("MadPlayer","MeinTestPasswort-123");
 for(String u:new String[]{"","space name","x:y","ä"}){try{PinnedClient.validateLogin(u,"valid-password-123");throw new AssertionError(u);}catch(IllegalArgumentException expected){}}
 for(String pw:new String[]{"short","test-password\n123","x".repeat(129)}){try{PinnedClient.validateLogin("battery",pw);throw new AssertionError();}catch(IllegalArgumentException expected){}}
 if(!PinnedClient.commandFailure("ESP_AUTH_FAILED\n").equals("ESP_AUTH_FAILED"))throw new AssertionError("missing safe error");
 for(String code:new String[]{"DECISION_CHANGED","DECISION_UNAVAILABLE"})if(!PinnedClient.commandFailure(code+"\n").equals(code))throw new AssertionError("missing decision error");
 for(String bad:new String[]{"secret=abcdef","ESP_AUTH_FAILED extra","",null})if(!PinnedClient.commandFailure(bad).isEmpty())throw new AssertionError("arbitrary error accepted");
 System.out.println("Endpoint, fingerprint and login validation: PASS");
 }}
