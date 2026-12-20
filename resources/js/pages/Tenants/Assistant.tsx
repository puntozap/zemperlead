import { Form, Head, Link } from '@inertiajs/react';

import Section from '../../components/window/Section';
import Window from '../../components/window/Window';
import type { Tenant } from '../../types';

interface Props {
    tenant: Tenant;
    assistant: { enabled: boolean; model: string; instructions: string; has_key: boolean };
}

/** Where the superadmin gives a company its AI assistant: which model, what it is told, and the key it uses. */
export default function Assistant({ tenant, assistant }: Props) {
    return (
        <>
            <Head title={`Asistente de ${tenant.name}`} />

            <Form action={`/tenants/${tenant.id}/assistant`} method="put" className="contents">
                {({ errors, processing }) => (
                    <Window
                        title={`Asistente de «${tenant.name}»`}
                        actions={
                            <Link href="/tenants" className="link shrink-0 text-sm">
                                ← Empresas
                            </Link>
                        }
                        aside={
                            <>
                                <Section title="Cómo funciona">
                                    <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                        Al activarlo, los usuarios de esta empresa ven un botón de chat en la barra
                                        derecha. Cada uno tiene su propia conversación, y solo los roles con permiso
                                        sobre «Chat con IA» lo usan.
                                    </p>
                                </Section>
                                <Section title="Clave y privacidad">
                                    <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                        La clave se guarda cifrada y nunca se vuelve a mostrar. Cada mensaje se cobra a
                                        esa clave, y su texto se envía al proveedor (DeepSeek) para que responda.
                                    </p>
                                </Section>
                            </>
                        }
                        footer={
                            <>
                                <button type="submit" disabled={processing} className="btn btn-primary">
                                    Guardar
                                </button>
                                <Link
                                    href="/tenants"
                                    className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                                >
                                    Cancelar
                                </Link>
                            </>
                        }
                    >
                        <div className="flex max-w-xl flex-col gap-4">
                            <label className="flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300">
                                <input
                                    type="checkbox"
                                    name="ai_enabled"
                                    value="1"
                                    defaultChecked={assistant.enabled}
                                    className="checkbox"
                                />
                                Activar el asistente de IA en esta empresa
                            </label>

                            <div className="flex flex-col gap-1">
                                <label htmlFor="ai_model" className="label">
                                    Modelo
                                </label>
                                <input
                                    id="ai_model"
                                    name="ai_model"
                                    defaultValue={assistant.model}
                                    placeholder="deepseek-chat"
                                    autoComplete="off"
                                    data-1p-ignore
                                    data-lpignore="true"
                                    data-bwignore
                                    data-protonpass-ignore="true"
                                    data-form-type="other"
                                    className="input font-mono"
                                />
                                {errors.ai_model && <p className="error">{errors.ai_model}</p>}
                            </div>

                            <div className="flex flex-col gap-1">
                                <label htmlFor="ai_key" className="label">
                                    Clave del proveedor
                                </label>
                                <input
                                    id="ai_key"
                                    name="ai_key"
                                    type="text"
                                    autoComplete="off"
                                    spellCheck={false}
                                    data-1p-ignore
                                    data-lpignore="true"
                                    data-bwignore
                                    data-protonpass-ignore="true"
                                    data-form-type="other"
                                    placeholder={
                                        assistant.has_key ? 'Guardada. Déjala vacía para conservarla.' : 'sk-…'
                                    }
                                    className="input font-mono [-webkit-text-security:disc]"
                                />
                                {errors.ai_key && <p className="error">{errors.ai_key}</p>}
                            </div>

                            <div className="flex flex-col gap-1">
                                <label htmlFor="ai_instructions" className="label">
                                    Instrucciones para el asistente
                                </label>
                                <textarea
                                    id="ai_instructions"
                                    name="ai_instructions"
                                    defaultValue={assistant.instructions}
                                    rows={8}
                                    maxLength={4000}
                                    placeholder="Ej.: Ayudas a los residentes del condominio con sus dudas sobre pagos, áreas comunes y reglamento."
                                    className="input"
                                />
                                {errors.ai_instructions && <p className="error">{errors.ai_instructions}</p>}
                            </div>
                        </div>
                    </Window>
                )}
            </Form>
        </>
    );
}
