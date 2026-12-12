package de.madplayer.batterylab;

import android.content.SharedPreferences;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyProperties;
import android.util.Base64;
import java.nio.charset.StandardCharsets;
import java.security.KeyStore;
import javax.crypto.Cipher;
import javax.crypto.KeyGenerator;
import javax.crypto.SecretKey;
import javax.crypto.spec.GCMParameterSpec;

// Optional local-only credential storage; the Android Keystore key is not exported.
final class LoginVault {
    private static final String ALIAS="BatteryLab.Companion.Login.v1";
    private static SecretKey key(boolean create)throws Exception{
        KeyStore ks=KeyStore.getInstance("AndroidKeyStore");ks.load(null);
        if(ks.containsAlias(ALIAS))return (SecretKey)ks.getKey(ALIAS,null);
        if(!create)throw new IllegalStateException("No saved key");
        KeyGenerator g=KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES,"AndroidKeyStore");
        g.init(new KeyGenParameterSpec.Builder(ALIAS,KeyProperties.PURPOSE_ENCRYPT|KeyProperties.PURPOSE_DECRYPT)
            .setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).setKeySize(256).build());
        return g.generateKey();
    }
    static void save(SharedPreferences prefs,String password,String binding)throws Exception{
        Cipher cipher=Cipher.getInstance("AES/GCM/NoPadding");cipher.init(Cipher.ENCRYPT_MODE,key(true));
        cipher.updateAAD(binding.getBytes(StandardCharsets.UTF_8));
        byte[] encrypted=cipher.doFinal(password.getBytes(StandardCharsets.UTF_8));
        if(!prefs.edit().putString("login_iv",Base64.encodeToString(cipher.getIV(),Base64.NO_WRAP))
            .putString("login_ciphertext",Base64.encodeToString(encrypted,Base64.NO_WRAP)).commit())throw new java.io.IOException("Credential storage failed");
    }
    static String load(SharedPreferences prefs,String binding)throws Exception{
        String iv=prefs.getString("login_iv",null),data=prefs.getString("login_ciphertext",null);
        if(iv==null||data==null)return "";
        Cipher cipher=Cipher.getInstance("AES/GCM/NoPadding");cipher.init(Cipher.DECRYPT_MODE,key(false),new GCMParameterSpec(128,Base64.decode(iv,Base64.NO_WRAP)));
        cipher.updateAAD(binding.getBytes(StandardCharsets.UTF_8));
        return new String(cipher.doFinal(Base64.decode(data,Base64.NO_WRAP)),StandardCharsets.UTF_8);
    }
    static void forget(SharedPreferences prefs){prefs.edit().remove("login_iv").remove("login_ciphertext").apply();}
}
