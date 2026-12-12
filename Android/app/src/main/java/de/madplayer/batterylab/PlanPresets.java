package de.madplayer.batterylab;

/** Values for a single LiFePO4 cell, not a pack. The PC validates each command. */
final class PlanPresets {
    static final String[] KEYS = {"ChargeA","ChargeV","EndA","DischargeA","DischargeV","RestMin","Cycles","MaxHours"};
    private static final String[] STANDARD = {"50","3.65","5","50","2.50","5","1","48"};
    private static final String[][] OPTIONS = {
        {"0.5","1","2","5","10","15","20","25","30","35","40","45","50"},
        {"3.40","3.45","3.50","3.55","3.60","3.65"},
        {"0.1","0.2","0.5","1","2","3","4","5","10"},
        {"0.5","1","2","5","10","15","20","25","30","35","40","45","50"},
        {"2.50","2.60","2.70","2.80","2.90","3.00"},
        {"0","1","2","5","10","15","30","60","120"},
        {"1","2","3","4","5","10","15","20"},
        {"1","2","4","8","12","24","48","72","96","168"}
    };
    static String[] standard(){return STANDARD.clone();}
    static String[] gentle(){String[] p=standard();p[0]="5";p[2]="0.5";p[3]="5";return p;}
    static String[] options(int i){return OPTIONS[i].clone();}
    static boolean complete(String[] values){
        if(values==null||values.length!=KEYS.length)return false;
        try{
            double[] n=new double[values.length];
            for(int i=0;i<values.length;i++){n[i]=Double.parseDouble(values[i]);if(!Double.isFinite(n[i]))return false;}
            return n[0]>0&&n[0]<=50&&n[1]>n[4]&&n[1]<=30&&n[2]>=0.1&&n[2]<n[0]&&n[2]<=10&&n[3]>0&&n[3]<=50&&n[4]>0&&n[5]>=0&&n[5]<=120&&n[6]>=1&&n[6]<=20&&n[6]==Math.floor(n[6])&&n[7]>=.1&&n[7]<=168;
        }catch(RuntimeException e){return false;}
    }
}
