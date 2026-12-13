package de.madplayer.batterylab;

import java.net.URI;
import java.util.Locale;
import java.util.regex.Pattern;
import java.io.IOException;

final class ReleaseRules {
    static final String REPO="MadPlayer87/MadPlayers-BatteryLab-for-YPSDZ-0550-Battery-Tester";
    static final String API="https://api.github.com/repos/"+REPO+"/releases/latest";
    static final long MAX_ASSET=100L*1024*1024;
    static final Pattern VERSION=Pattern.compile("(0|[1-9][0-9]{0,5})\\.(0|[1-9][0-9]{0,5})\\.(0|[1-9][0-9]{0,5})");
    static boolean newer(String candidate,String current){
        if(!VERSION.matcher(candidate).matches()||!VERSION.matcher(current).matches())return false;
        String[] a=candidate.split("\\."),b=current.split("\\.");
        for(int i=0;i<3;i++){int x=Integer.parseInt(a[i]),y=Integer.parseInt(b[i]);if(x!=y)return x>y;}return false;
    }
    static boolean allowed(String url){try{URI u=URI.create(url);String h=u.getHost();return "https".equals(u.getScheme())&&u.getUserInfo()==null&&u.getPort()==-1&&("api.github.com".equals(h)||"github.com".equals(h)||"release-assets.githubusercontent.com".equals(h)||"objects.githubusercontent.com".equals(h)||"github-releases.githubusercontent.com".equals(h));}catch(Exception e){return false;}}
    static String checksum(String body,String name)throws IOException{
        String found=null;
        for(String line:body.split("\\r?\\n")){String[] f=line.trim().split("\\s+");if(f.length!=2||!f[1].replaceFirst("^\\*","").equals(name))continue;
            if(found!=null||!f[0].matches("[0-9a-fA-F]{64}"))throw new IOException("Invalid checksum entry");found=f[0].toLowerCase(Locale.ROOT);}
        if(found==null)throw new IOException("Missing SHA-256 for "+name);return found;
    }
    static String hex(byte[] b){StringBuilder s=new StringBuilder();for(byte v:b)s.append(String.format(Locale.ROOT,"%02x",v&255));return s.toString();}
}
