package de.madplayer.batterylab;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.cert.CertificateException;
import java.security.cert.X509Certificate;
import java.util.Base64;
import java.util.Locale;
import javax.net.ssl.HttpsURLConnection;
import javax.net.ssl.SSLContext;
import javax.net.ssl.TrustManager;
import javax.net.ssl.X509TrustManager;

// Deliberately only private IPv4 addresses and the dedicated TLS port.
// A full SHA-256 certificate pin is copied from the local BatteryLab window.
final class PinnedClient {
 static volatile String clientId=java.util.UUID.randomUUID().toString();
    static String host(String input) {
        String s=input.trim();
        if(s.startsWith("https://")) s=s.substring(8);
        if(s.endsWith(":8766")) s=s.substring(0,s.length()-5);
        if(!s.matches("[0-9]{1,3}(\\.[0-9]{1,3}){3}")) throw new IllegalArgumentException("Private IPv4 required (192.168.x.x)");
        String[] parts=s.split("\\."); int[] n=new int[4];
        for(int i=0;i<4;i++){n[i]=Integer.parseInt(parts[i]); if(n[i]>255)throw new IllegalArgumentException("IPv4 invalid");}
        if(!(n[0]==10 || n[0]==172&&n[1]>=16&&n[1]<=31 || n[0]==192&&n[1]==168))throw new IllegalArgumentException("Private IPv4 required");
        return n[0]+"."+n[1]+"."+n[2]+"."+n[3];
    }
    static String pin(String input) {
        String s=input.trim().replaceFirst("(?i)^SHA-256:\\s*", "").replaceAll("[\\s:]", "").toLowerCase(Locale.ROOT);
        if(!s.matches("[0-9a-f]{64}"))throw new IllegalArgumentException("Full SHA-256 fingerprint (64 hex characters) required");
        return s;
    }
    static byte[] unhex(String s){byte[] b=new byte[s.length()/2];for(int i=0;i<b.length;i++)b[i]=(byte)Integer.parseInt(s.substring(i*2,i*2+2),16);return b;}
    static void verify(X509Certificate certificate,byte[] expected)throws CertificateException{
        try{certificate.checkValidity();byte[] got=MessageDigest.getInstance("SHA-256").digest(certificate.getEncoded());if(!MessageDigest.isEqual(got,expected))throw new CertificateException("BatteryLab certificate fingerprint mismatch");}
        catch(CertificateException e){throw e;}catch(Exception e){throw new CertificateException(e);}
    }
    static String snapshot(String address,String fingerprint,String password,String language)throws Exception{
        return snapshot(address,fingerprint,"battery",password,language);
    }
    static String snapshot(String address,String fingerprint,String username,String password,String language)throws Exception{
        return request(address,fingerprint,username,password,"/api/app/v1/snapshot?lang="+("en".equals(language)?"en":"de"),null);
    }
    static String devices(String address,String fingerprint,String username,String password)throws Exception{
        return request(address,fingerprint,username,password,"/api/app/v1/devices",null);
    }
    static String action(String address,String fingerprint,String username,String password,String json)throws Exception{
        if(json==null||json.getBytes(StandardCharsets.UTF_8).length>4096)throw new IllegalArgumentException("Invalid command");
        return request(address,fingerprint,username,password,"/api/app/v1/action",json);
    }
    static void validateLogin(String username,String password){
        if(!username.matches("[!-~]{1,64}")||username.contains(":"))throw new IllegalArgumentException("Username: 1–64 ASCII characters, no colon or spaces");
        int bytes=password.getBytes(StandardCharsets.UTF_8).length;
        if(bytes<12||bytes>128||password.codePoints().anyMatch(Character::isISOControl))throw new IllegalArgumentException("Password: 12–128 UTF-8 bytes, no control characters");
    }
    static String commandFailure(String response){
        String s=response==null?"":response.trim();
        switch(s){
            case "DECISION_CHANGED": case "DECISION_UNAVAILABLE":
            case "TICKET_EXPIRED": case "CONNECTION_CHANGED": case "DEVICE_UNAVAILABLE":
            case "USB_NOT_FOUND": case "USB_OPEN_FAILED": case "INVALID_ENDPOINT": case "PC_CODE_REQUIRED":
            case "TCP_UNREACHABLE": case "ESP_AUTH_FAILED": case "ESP_NOT_READY": case "ESP_USB_WAIT":
            case "BRIDGE_HANDSHAKE_FAILED": case "CONNECT_FAILED": case "COMMAND_REJECTED": return s;
            default:return "";
        }
    }
    private static String request(String address,String fingerprint,String username,String password,String path,String body)throws Exception{
        String ip=host(address);byte[] expected=unhex(pin(fingerprint));
        validateLogin(username,password);
        X509TrustManager trust=new X509TrustManager(){
            public X509Certificate[] getAcceptedIssuers(){return new X509Certificate[0];}
            public void checkClientTrusted(X509Certificate[] chain,String auth)throws CertificateException{throw new CertificateException("Client certificates unsupported");}
            public void checkServerTrusted(X509Certificate[] chain,String auth)throws CertificateException{if(chain==null||chain.length==0)throw new CertificateException("No server certificate");verify(chain[0],expected);}
        };
        SSLContext ssl=SSLContext.getInstance("TLS");ssl.init(null,new TrustManager[]{trust},null);
        URL url=new URL("https://"+ip+":8766"+path);
        HttpsURLConnection c=(HttpsURLConnection)url.openConnection(java.net.Proxy.NO_PROXY);
        c.setSSLSocketFactory(ssl.getSocketFactory());
        // Identity is the out-of-band pinned certificate, rather than a mutable DHCP IP.
        c.setHostnameVerifier((hostname,session)->{try{if(!ip.equals(hostname))return false;verify((X509Certificate)session.getPeerCertificates()[0],expected);return true;}catch(Exception e){return false;}});
        c.setInstanceFollowRedirects(false);c.setConnectTimeout(6000);c.setReadTimeout(body==null?(path.equals("/api/app/v1/devices")?9000:5500):14000);c.setUseCaches(false);c.setRequestMethod(body==null?"GET":"POST");
        c.setRequestProperty("Authorization","Basic "+Base64.getEncoder().encodeToString((username+":"+password).getBytes(StandardCharsets.UTF_8)));
        c.setRequestProperty("Accept","application/json");
 c.setRequestProperty("X-BatteryLab-Client",clientId);
        try{
            if(body!=null){byte[] data=body.getBytes(StandardCharsets.UTF_8);c.setDoOutput(true);c.setFixedLengthStreamingMode(data.length);c.setRequestProperty("Content-Type","application/json");c.setRequestProperty("X-BatteryLab-Action","1");try(java.io.OutputStream out=c.getOutputStream()){out.write(data);}}
            int code=c.getResponseCode();if(code!=200){
                // Do not echo arbitrary server text or credentials; never retry a command.
                String reason="";
                if(code==409&&body!=null){try(InputStream in=c.getErrorStream()){
                    if(in!=null){byte[] data=new byte[128];int n=0,r;while(n<data.length&&(r=in.read(data,n,data.length-n))>0)n+=r;
                    if(n<data.length)reason=commandFailure(new String(data,0,n,StandardCharsets.UTF_8));}
                }catch(Exception ignored){}}
                throw new java.io.IOException(reason.isEmpty()?"HTTP "+code+(body==null?"":" — check PC and refresh before retrying"):reason);
            }
            try(InputStream in=c.getInputStream();ByteArrayOutputStream out=new ByteArrayOutputStream()){
                byte[] buf=new byte[4096];int read;while((read=in.read(buf))!=-1){if(out.size()+read>2_000_000)throw new java.io.IOException("Snapshot too large");out.write(buf,0,read);}return new String(out.toByteArray(),StandardCharsets.UTF_8);
            }
        }finally{c.disconnect();}
    }
}
