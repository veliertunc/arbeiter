import { ActivityIndicator, StyleSheet, Text, TextInput, TouchableOpacity, View } from "react-native";
import type { Auth } from "../hooks/useAuth";
import type { SignInForm } from "../types";

const FORMS: Record<SignInForm, { label: string; field: string; placeholder: string }> = {
  email: { label: "Email", field: "EMAIL ADDRESS", placeholder: "you@example.com" },
  username: { label: "Username", field: "USERNAME", placeholder: "3–30 letters, digits or _" },
  phone: { label: "Phone", field: "PHONE NUMBER", placeholder: "+1 415 555 0123" },
};

export function AuthCard({ auth: props }: { auth: Auth }) {
  const forms: SignInForm[] = ["email", ...(props.methods?.username ? ["username" as const] : []), ...(props.methods?.phone ? ["phone" as const] : [])];
  const current = FORMS[props.form];
  const action = props.form === "phone" && !props.codeSent ? "Text me a code" : props.isSignUp ? "Create account" : "Continue securely";
  if (props.busy && !props.user) return <View style={styles.card}><ActivityIndicator color="#5b49dc" style={{ marginVertical: 35 }}/></View>;
  return <View style={styles.card}>
    {props.user ? <View style={styles.account}>
      <View style={styles.avatar}><Text style={styles.avatarText}>{props.user.name?.[0]?.toUpperCase() ?? "A"}</Text></View>
      <Text style={styles.accountName}>{props.user.name || "Your account"}</Text>
      <Text style={styles.accountEmail}>{props.user.email || props.user.username || props.user.phone}</Text>
      <View style={styles.verified}><View style={styles.dot}/><Text style={styles.verifiedText}>{props.user.email_verified ? "Email verified" : "Session authenticated"}</Text></View>
      <TouchableOpacity style={styles.primary} onPress={() => void props.signOut()}><Text style={styles.primaryText}>Sign out</Text></TouchableOpacity>
    </View> : <>
      <Text style={styles.formTitle}>{props.isSignUp ? "Get started" : "Sign in"}</Text>
      <Text style={styles.formHint}>{props.isSignUp ? "Set up your Arbeiter account." : "Enter your details to continue."}</Text>
      {props.isSignUp && <><Text style={styles.label}>NAME <Text style={styles.optional}>OPTIONAL</Text></Text><TextInput style={styles.input} placeholder="Your name" value={props.name} onChangeText={props.setName} autoCapitalize="words"/></>}
      {forms.length > 1 && <View style={styles.options}>{forms.map(id => <TouchableOpacity key={id} accessibilityRole="button" accessibilityState={{ selected: props.form === id }} style={[styles.option, props.form === id && styles.optionActive]} onPress={() => props.chooseForm(id)}><Text style={styles.optionText}>{FORMS[id].label}</Text></TouchableOpacity>)}</View>}
      <Text style={styles.label}>{current.field}</Text>
      <TextInput style={styles.input} placeholder={current.placeholder} value={props.login} onChangeText={props.setLogin} editable={!props.codeSent} keyboardType={props.form === "email" ? "email-address" : props.form === "phone" ? "phone-pad" : "default"} autoCapitalize="none" autoCorrect={false} autoComplete={props.form === "phone" ? "tel" : props.form}/>
      {props.form === "phone" ? props.codeSent && <>
        <Text style={styles.label}>CODE</Text>
        <TextInput style={styles.input} placeholder="6 digits" value={props.code} onChangeText={props.setCode} keyboardType="number-pad" maxLength={6} autoComplete="one-time-code"/>
      </> : <>
        <Text style={styles.label}>PASSWORD</Text>
        <TextInput style={styles.input} placeholder={props.isSignUp ? "At least 12 characters" : "Your password"} value={props.password} onChangeText={props.setPassword} secureTextEntry autoComplete={props.isSignUp ? "new-password" : "current-password"}/>
      </>}
      <TouchableOpacity style={styles.primary} onPress={() => void props.submit()} disabled={props.busy}>
        <Text style={styles.primaryText}>{props.busy ? "Connecting…" : action}</Text><Text style={styles.arrow}>→</Text>
      </TouchableOpacity>
      <View style={styles.switchRow}><Text style={styles.switchText}>{props.isSignUp ? "Already have an account?" : "New to Arbeiter?"}</Text><Text onPress={() => props.setIsSignUp(!props.isSignUp)} style={styles.switchAction}>{props.isSignUp ? "Sign in" : "Create account"}</Text></View>
      {props.codeSent && <Text onPress={() => props.chooseForm("phone")} style={[styles.switchAction, styles.restart]}>Change the number or get a new code</Text>}
      {!!props.methods?.oauth.length && <>
        <Text style={styles.or}>OR CONTINUE WITH</Text>
        <View style={styles.options}>{props.methods.oauth.map(option => <TouchableOpacity key={option.id} accessibilityRole="button" style={styles.option} disabled={props.busy} onPress={() => void props.openSocial(option.id)}><Text style={styles.optionText}>{option.name}</Text></TouchableOpacity>)}</View>
      </>}
    </>}
    {props.message ? <Text style={styles.message}>{props.message}</Text> : null}
  </View>;
}

const styles = StyleSheet.create({
  card: { backgroundColor: "white", borderWidth: 1, borderColor: "#eceef4", borderRadius: 13, padding: 20, shadowColor: "#252e4b", shadowOpacity: .05, shadowRadius: 18, elevation: 2 },
  formTitle: { fontSize: 17, fontWeight: "700", color: "#1a2434" },
  formHint: { fontSize: 10, color: "#8b95a4", marginTop: 4, marginBottom: 20 },
  label: { fontSize: 8, letterSpacing: .8, color: "#647083", fontWeight: "700", marginBottom: 6, marginTop: 12 },
  optional: { color: "#a1a9b5", fontWeight: "500" },
  input: { height: 43, borderWidth: 1, borderColor: "#e7e9f0", borderRadius: 7, paddingHorizontal: 12, fontSize: 12, color: "#243044", backgroundColor: "#fff" },
  primary: { height: 45, backgroundColor: "#5b49dc", borderRadius: 7, marginTop: 20, alignItems: "center", justifyContent: "center", flexDirection: "row" },
  primaryText: { color: "white", fontSize: 11, fontWeight: "700" },
  arrow: { color: "white", position: "absolute", right: 15 },
  switchRow: { flexDirection: "row", justifyContent: "center", gap: 5, marginTop: 17 },
  switchText: { fontSize: 9, color: "#8d97a6" },
  switchAction: { fontSize: 9, color: "#5b49dc", fontWeight: "700" },
  options: { flexDirection: "row", flexWrap: "wrap", gap: 8, marginTop: 8 },
  option: { minHeight: 38, paddingHorizontal: 13, borderWidth: 1, borderColor: "#e7e9f0", borderRadius: 7, alignItems: "center", justifyContent: "center" },
  optionActive: { borderColor: "#5b49dc", backgroundColor: "#f3f1ff" },
  optionText: { fontSize: 11, fontWeight: "600", color: "#243044" },
  restart: { textAlign: "center", marginTop: 14 },
  or: { fontSize: 8, letterSpacing: .8, color: "#8d97a6", fontWeight: "700", textAlign: "center", marginTop: 20, marginBottom: 2 },
  account: { alignItems: "center", paddingVertical: 10 },
  avatar: { width: 55, height: 55, borderRadius: 28, backgroundColor: "#e9e6ff", alignItems: "center", justifyContent: "center" },
  avatarText: { fontSize: 21, color: "#5946d6", fontWeight: "700" },
  accountName: { fontSize: 15, fontWeight: "700", color: "#1a2434", marginTop: 12 },
  accountEmail: { fontSize: 10, color: "#8490a0", marginTop: 4 },
  verified: { flexDirection: "row", alignItems: "center", gap: 6, paddingVertical: 9 },
  verifiedText: { fontSize: 9, color: "#568a73" },
  dot: { width: 6, height: 6, borderRadius: 4, backgroundColor: "#25b982" },
  message: { fontSize: 10, color: "#5b49dc", textAlign: "center", marginTop: 13 },
});
