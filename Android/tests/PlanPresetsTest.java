package de.madplayer.batterylab;
public final class PlanPresetsTest {
    static void check(boolean ok){if(!ok)throw new AssertionError();}
    public static void main(String[] args){
        String[] a=PlanPresets.standard();check(PlanPresets.complete(a));check(a.length==8);check(a[0].equals("50")&&a[1].equals("3.65")&&a[2].equals("5")&&a[3].equals("50")&&a[4].equals("2.50"));
        String[] b=PlanPresets.gentle();check(PlanPresets.complete(b)&&b[0].equals("5")&&b[2].equals("0.5"));
        a[0]="";check(!PlanPresets.complete(a));check(PlanPresets.standard()[0].equals("50"));
        a=PlanPresets.standard();a[6]="1.5";check(!PlanPresets.complete(a));a[6]="1";a[2]="50";check(!PlanPresets.complete(a));a[2]="NaN";check(!PlanPresets.complete(a));
        for(int i=0;i<8;i++){String[] choices=PlanPresets.options(i);check(choices.length>0);for(String v:choices)check(Double.isFinite(Double.parseDouble(v)));}
        System.out.println("Plan preset checks passed");
    }
}
