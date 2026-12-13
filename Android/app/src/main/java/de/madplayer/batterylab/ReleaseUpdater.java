package de.madplayer.batterylab;

import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.content.pm.Signature;
import android.net.Uri;
import android.os.Build;
import java.io.*;
import java.net.*;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.HashSet;
import java.util.Set;
import javax.net.ssl.HttpsURLConnection;
import org.json.*;

final class ReleaseUpdater {
    static final class Asset {
        final String name,url; final long size;
        Asset(JSONObject a,String expected,String tag,long max)throws Exception{
            name=a.getString("name");url=a.getString("browser_download_url");size=a.getLong("size");
            if(!name.equals(expected)||!url.equals("https://github.com/"+ReleaseRules.REPO+"/releases/download/"+tag+"/"+name)||size<=0||size>max)throw new IOException("Invalid release asset");
        }
    }
    static final class Release {final String version;final Asset apk,sums;Release(String v,Asset a,Asset s){version=v;apk=a;sums=s;}}
    static final class Download {final Release release;final File file;final String hash;Download(Release r,File f,String h){release=r;file=f;hash=h;}}
    static HttpsURLConnection connect(String address)throws Exception{
        for(int i=0;i<=5;i++){
            if(!ReleaseRules.allowed(address))throw new IOException("Untrusted update URL");
            HttpsURLConnection c=(HttpsURLConnection)new URL(address).openConnection();c.setInstanceFollowRedirects(false);c.setConnectTimeout(10000);c.setReadTimeout(15000);c.setRequestProperty("User-Agent","MadPlayers-BatteryLab-Android");c.setRequestProperty("Accept","application/vnd.github+json, application/octet-stream, */*");
            int code=c.getResponseCode();if(code==200)return c;
            String next=c.getHeaderField("Location");c.disconnect();if(code>=300&&code<400&&next!=null){address=new URL(new URL(address),next).toString();continue;}throw new IOException("GitHub HTTP "+code);
        }throw new IOException("Too many redirects");
    }
    static byte[] read(String url,int max)throws Exception{
        HttpsURLConnection c=connect(url);try(InputStream in=c.getInputStream();ByteArrayOutputStream out=new ByteArrayOutputStream()){
            byte[] buf=new byte[16384];int n;while((n=in.read(buf))!=-1){if(out.size()+n>max)throw new IOException("Update metadata too large");out.write(buf,0,n);}return out.toByteArray();
        }finally{c.disconnect();}
    }
    static String installedVersion(Context c)throws Exception{return c.getPackageManager().getPackageInfo(c.getPackageName(),0).versionName;}
    static Release check(Context context)throws Exception{
        JSONObject j=new JSONObject(new String(read(ReleaseRules.API,1024*1024),StandardCharsets.UTF_8));String tag=j.getString("tag_name"),v=tag.startsWith("v")?tag.substring(1):tag;
        if(j.getBoolean("draft")||j.getBoolean("prerelease")||!ReleaseRules.VERSION.matcher(v).matches())throw new IOException("Invalid stable release");if(!ReleaseRules.newer(v,installedVersion(context)))return null;
        String name="BatteryLab-Companion-"+v+"-release.apk";Asset apk=null,sums=null;JSONArray a=j.getJSONArray("assets");for(int i=0;i<a.length();i++){JSONObject x=a.getJSONObject(i);String n=x.getString("name");if(n.equals(name)){if(apk!=null)throw new IOException("Duplicate APK");apk=new Asset(x,name,tag,ReleaseRules.MAX_ASSET);}if(n.equals("SHA256SUMS-Android.txt")){if(sums!=null)throw new IOException("Duplicate checksum");sums=new Asset(x,n,tag,256*1024);}}
        if(apk==null||sums==null)throw new IOException("Release assets incomplete");return new Release(v,apk,sums);
    }
    static File updateFile(Context c){return new File(new File(c.getCacheDir(),"verified-update"),"update.apk");}
    static long code(PackageInfo p){return Build.VERSION.SDK_INT>=28?p.getLongVersionCode():p.versionCode;}
    static Set<String> signers(PackageInfo p)throws Exception{
        Signature[] sig=Build.VERSION.SDK_INT>=28?(p.signingInfo==null?null:p.signingInfo.getApkContentsSigners()):p.signatures;
        if(sig==null||sig.length==0)throw new IOException("Missing APK signer");Set<String> result=new HashSet<>();for(Signature s:sig)result.add(ReleaseRules.hex(MessageDigest.getInstance("SHA-256").digest(s.toByteArray())));return result;
    }
    static void validatePackage(Context c,File f,Release r)throws Exception{
        PackageManager pm=c.getPackageManager();int flags=Build.VERSION.SDK_INT>=28?PackageManager.GET_SIGNING_CERTIFICATES:PackageManager.GET_SIGNATURES;
        PackageInfo installed=pm.getPackageInfo(c.getPackageName(),flags),candidate=pm.getPackageArchiveInfo(f.getAbsolutePath(),flags);
        if(candidate==null||!c.getPackageName().equals(candidate.packageName)||!r.version.equals(candidate.versionName)||code(candidate)<=code(installed)||!ReleaseRules.newer(candidate.versionName,installed.versionName)||!signers(installed).equals(signers(candidate)))throw new IOException("APK package, version or signing certificate mismatch");
    }
    static void verify(Context c,Download d)throws Exception{
        if(d.file.length()!=d.release.apk.size)throw new IOException("APK size mismatch");MessageDigest h=MessageDigest.getInstance("SHA-256");try(InputStream in=new FileInputStream(d.file)){byte[] b=new byte[65536];int n;while((n=in.read(b))!=-1)h.update(b,0,n);}if(!ReleaseRules.hex(h.digest()).equals(d.hash))throw new IOException("APK SHA-256 mismatch");validatePackage(c,d.file,d.release);
    }
    static Download download(Context c,Release r)throws Exception{
        byte[] raw=read(r.sums.url,256*1024);if(raw.length!=r.sums.size)throw new IOException("Checksum size mismatch");String hash=ReleaseRules.checksum(new String(raw,StandardCharsets.UTF_8),r.apk.name);
        File target=updateFile(c),dir=target.getParentFile();if(!dir.isDirectory()&&!dir.mkdirs())throw new IOException("Cannot create update cache");File temp=File.createTempFile("download-",".apk",dir);
        try{HttpsURLConnection connection=connect(r.apk.url);try(InputStream in=connection.getInputStream();FileOutputStream out=new FileOutputStream(temp)){byte[] b=new byte[65536];long total=0;int n;while((n=in.read(b))!=-1){total+=n;if(total>r.apk.size)throw new IOException("APK too large");out.write(b,0,n);}out.getFD().sync();}finally{connection.disconnect();}
            verify(c,new Download(r,temp,hash));if(target.exists()&&!target.delete())throw new IOException("Cannot replace cached APK");if(!temp.renameTo(target))throw new IOException("Cannot store verified APK");return new Download(r,target,hash);
        }finally{temp.delete();}
    }
    static Intent installer(Context c){Uri uri=Uri.parse("content://"+c.getPackageName()+".updates/update.apk");return new Intent(Intent.ACTION_VIEW).setDataAndType(uri,"application/vnd.android.package-archive").addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);}
}
